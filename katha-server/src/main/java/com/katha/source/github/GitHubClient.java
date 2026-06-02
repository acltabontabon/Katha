package com.katha.source.github;

import com.katha.domain.ActivityKind;
import com.katha.domain.RawActivity;
import com.katha.domain.TimeRange;
import com.katha.source.SourceException;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import org.springframework.stereotype.Component;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;

/**
 * GitHub source client (REST). Ports Go {@code internal/integration/github.HTTPClient}: verifies a
 * PAT and fetches the user's activity for a range from the events API, issue/PR search, and per-repo
 * commits (scanned in parallel). Raw HTTP — not an AI call.
 */
@Component
public class GitHubClient {

    private static final String BASE_URL = "https://api.github.com";
    private static final int MAX_REPOS_TO_SCAN = 20;
    private static final int SEARCH_PAGE_SIZE = 100;
    private static final int MAX_SEARCH_PAGES = 3;
    private static final int REPO_PAGE_SIZE = 100;
    private static final int MAX_REPO_PAGES = 3;
    private static final Duration REQUEST_TIMEOUT = Duration.ofSeconds(12);
    private static final Duration REPO_COMMIT_TIMEOUT = Duration.ofSeconds(6);
    private static final DateTimeFormatter DAY = DateTimeFormatter.ofPattern("yyyy-MM-dd").withZone(ZoneOffset.UTC);

    private final ObjectMapper mapper;
    private final HttpClient http = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(8)).build();

    public GitHubClient(ObjectMapper mapper) {
        this.mapper = mapper;
    }

    public record Profile(String username, String avatarUrl) {
    }

    public record ActivitySummary(int commitCount, int pullRequestCount, int issueCount,
                                  int repositoryCount, int skippedRepoCount, List<String> skippedRepoDetails,
                                  int partialFailureCount) {
    }

    public record FetchResult(List<RawActivity> activities, ActivitySummary summary) {
    }

    public Profile verifyToken(String token) {
        HttpResponse<String> res = send(get(BASE_URL + "/user", token));
        mapStatusToError(res);
        try {
            JsonNode n = mapper.readTree(res.body());
            return new Profile(n.path("login").asString(""), n.path("avatar_url").asString(""));
        } catch (Exception e) {
            throw new SourceException(SourceException.Code.UNKNOWN, "Couldn't parse GitHub profile.", e.getMessage());
        }
    }

    public FetchResult fetchActivity(String token, TimeRange tr) {
        Profile profile = verifyToken(token);
        List<RepoRef> repos = fetchAccessibleRepos(token);

        List<RawActivity> activities = new ArrayList<>(256);
        int skippedRepoCount = 0;
        int partialFailureCount = 0;
        List<String> skippedRepoDetails = new ArrayList<>();

        addIfPresent(activities, () -> fetchEvents(token, profile.username(), tr));
        addIfPresent(activities, () -> searchIssuesAndPRs(token, profile.username(), tr, true));
        addIfPresent(activities, () -> searchIssuesAndPRs(token, profile.username(), tr, false));

        List<RepoRef> toScan = repos.size() > MAX_REPOS_TO_SCAN ? repos.subList(0, MAX_REPOS_TO_SCAN) : repos;
        try (ExecutorService pool = Executors.newVirtualThreadPerTaskExecutor()) {
            List<Future<List<RawActivity>>> futures = new ArrayList<>();
            for (RepoRef repo : toScan) {
                futures.add(pool.submit(() -> fetchRepoCommits(token, profile.username(), repo, tr)));
            }
            for (int i = 0; i < futures.size(); i++) {
                try {
                    activities.addAll(futures.get(i).get(REPO_COMMIT_TIMEOUT.toMillis() + 2000,
                            java.util.concurrent.TimeUnit.MILLISECONDS));
                } catch (Exception e) {
                    skippedRepoCount++;
                    partialFailureCount++;
                    skippedRepoDetails.add(toScan.get(i).fullName() + " skipped");
                }
            }
        }

        List<RawActivity> deduped = dedupe(activities);
        deduped.sort((a, b) -> a.timestamp().compareTo(b.timestamp()));

        int commits = 0, prs = 0, issues = 0;
        for (RawActivity a : deduped) {
            switch (a.type()) {
                case ActivityKind.COMMIT -> commits++;
                case ActivityKind.PULL_REQUEST -> prs++;
                case ActivityKind.ISSUE -> issues++;
                default -> { }
            }
        }
        var summary = new ActivitySummary(commits, prs, issues, Math.min(repos.size(), MAX_REPOS_TO_SCAN),
                skippedRepoCount, skippedRepoDetails, partialFailureCount);
        if (deduped.isEmpty()) {
            throw new SourceException(SourceException.Code.NO_ACTIVITY,
                    "GitHub is connected, but I couldn't find activity for this range.");
        }
        return new FetchResult(deduped, summary);
    }

    // ---- internal fetchers -------------------------------------------------

    private interface Fetcher {
        List<RawActivity> fetch();
    }

    private void addIfPresent(List<RawActivity> sink, Fetcher f) {
        try {
            sink.addAll(f.fetch());
        } catch (SourceException e) {
            if (e.code() != SourceException.Code.NO_ACTIVITY) {
                throw e;
            }
        }
    }

    private List<RawActivity> fetchEvents(String token, String username, TimeRange tr) {
        HttpResponse<String> res = send(get(BASE_URL + "/users/" + username + "/events?per_page=100", token));
        mapStatusToError(res);
        List<RawActivity> out = new ArrayList<>();
        try {
            for (JsonNode event : mapper.readTree(res.body())) {
                Instant occurredAt = parseInstant(event.path("created_at").asString(""));
                if (occurredAt == null || occurredAt.isBefore(tr.from()) || occurredAt.isAfter(tr.to())) {
                    continue;
                }
                RawActivity a = mapEvent(event, occurredAt);
                if (a != null) {
                    out.add(a);
                }
            }
        } catch (Exception e) {
            throw new SourceException(SourceException.Code.UNKNOWN, "Couldn't parse GitHub activity.", e.getMessage());
        }
        if (out.isEmpty()) {
            throw new SourceException(SourceException.Code.NO_ACTIVITY, "No matching events found for this range.");
        }
        return out;
    }

    private List<RawActivity> searchIssuesAndPRs(String token, String username, TimeRange tr, boolean pullRequests) {
        String typeFilter = pullRequests ? "is:pr" : "is:issue";
        String activityType = pullRequests ? ActivityKind.PULL_REQUEST : ActivityKind.ISSUE;
        String start = DAY.format(tr.from());
        String end = DAY.format(tr.to());
        List<RawActivity> out = new ArrayList<>();
        for (int page = 1; page <= MAX_SEARCH_PAGES; page++) {
            String query = "author:" + username + " " + typeFilter + " updated:" + start + ".." + end;
            String endpoint = BASE_URL + "/search/issues?q=" + enc(query)
                    + "&sort=updated&order=desc&per_page=" + SEARCH_PAGE_SIZE + "&page=" + page;
            HttpResponse<String> res = send(get(endpoint, token));
            mapStatusToError(res);
            JsonNode items;
            try {
                items = mapper.readTree(res.body()).path("items");
            } catch (Exception e) {
                throw new SourceException(SourceException.Code.UNKNOWN, "Couldn't parse GitHub search results.", e.getMessage());
            }
            if (!items.isArray() || items.isEmpty()) {
                break;
            }
            for (JsonNode item : items) {
                Instant ts = parseInstant(item.path("updated_at").asString(""));
                if (ts == null) {
                    continue;
                }
                String repo = repoFromUrl(item.path("repository_url").asString(""));
                String desc = pullRequests ? "Opened or updated a pull request." : "Opened or updated an issue.";
                out.add(new RawActivity(
                        "search-" + item.path("id").asLong(),
                        "github", activityType, item.path("title").asString(""), desc,
                        repo, item.path("html_url").asString(""), ts,
                        meta("origin", "search"), List.of("github")));
            }
            if (items.size() < SEARCH_PAGE_SIZE) {
                break;
            }
        }
        if (out.isEmpty()) {
            throw new SourceException(SourceException.Code.NO_ACTIVITY,
                    pullRequests ? "No matching PRs found for this range." : "No matching issues found for this range.");
        }
        return out;
    }

    private record RepoRef(String fullName, String name, boolean isPrivate) {
    }

    private List<RepoRef> fetchAccessibleRepos(String token) {
        List<RepoRef> repos = new ArrayList<>();
        for (int page = 1; page <= MAX_REPO_PAGES; page++) {
            String endpoint = BASE_URL + "/user/repos?per_page=" + REPO_PAGE_SIZE + "&page=" + page + "&sort=pushed";
            HttpResponse<String> res = send(get(endpoint, token));
            mapStatusToError(res);
            JsonNode arr;
            try {
                arr = mapper.readTree(res.body());
            } catch (Exception e) {
                throw new SourceException(SourceException.Code.UNKNOWN, "Couldn't parse repository list.", e.getMessage());
            }
            if (!arr.isArray()) {
                break;
            }
            int before = repos.size();
            for (JsonNode r : arr) {
                repos.add(new RepoRef(r.path("full_name").asString(""), r.path("name").asString(""),
                        r.path("private").asBoolean(false)));
            }
            if (repos.size() - before < REPO_PAGE_SIZE) {
                break;
            }
        }
        return repos;
    }

    private List<RawActivity> fetchRepoCommits(String token, String username, RepoRef repo, TimeRange tr) {
        String endpoint = BASE_URL + "/repos/" + repo.fullName() + "/commits?since="
                + enc(DateTimeFormatter.ISO_INSTANT.format(tr.from())) + "&until="
                + enc(DateTimeFormatter.ISO_INSTANT.format(tr.to())) + "&per_page=100";
        HttpResponse<String> res = send(get(endpoint, token), REPO_COMMIT_TIMEOUT);
        mapStatusToError(res);
        List<RawActivity> out = new ArrayList<>();
        try {
            JsonNode arr = mapper.readTree(res.body());
            if (!arr.isArray()) {
                return out;
            }
            for (JsonNode commit : arr) {
                if (!commitMatchesUser(commit, username)) {
                    continue;
                }
                Instant at = parseInstant(commit.path("commit").path("author").path("date").asString(""));
                if (at == null) {
                    continue;
                }
                String message = commit.path("commit").path("message").asString("");
                String title = message;
                int nl = title.indexOf('\n');
                if (nl > 0) {
                    title = title.substring(0, nl);
                }
                String sha = commit.path("sha").asString("");
                out.add(new RawActivity("commit-" + sha, "github", ActivityKind.COMMIT, title, "Authored commit.",
                        repo.fullName(), commit.path("html_url").asString(""), at,
                        meta("sha", sha, "origin", "commits_api"), List.of("github")));
            }
        } catch (Exception e) {
            throw new SourceException(SourceException.Code.UNKNOWN, "Couldn't parse commits.", e.getMessage());
        }
        return out;
    }

    private static boolean commitMatchesUser(JsonNode commit, String username) {
        JsonNode author = commit.path("author");
        if (author.isObject() && author.path("login").asString("").equalsIgnoreCase(username)) {
            return true;
        }
        String name = commit.path("commit").path("author").path("name").asString("");
        String email = commit.path("commit").path("author").path("email").asString("");
        return (name + " " + email).toLowerCase().contains(username.toLowerCase());
    }

    private static RawActivity mapEvent(JsonNode event, Instant occurredAt) {
        String repo = event.path("repo").path("name").asString("");
        String type = event.path("type").asString("");
        String id = event.path("id").asString("");
        JsonNode payload = event.path("payload");
        return switch (type) {
            case "PushEvent" -> {
                int size = payload.path("size").asInt(1);
                if (size <= 0) {
                    size = 1;
                }
                yield raw(id, ActivityKind.COMMIT, "Pushed commits", "Pushed " + size + " commit(s).",
                        repo, repoUrl(repo), occurredAt, type);
            }
            case "PullRequestEvent" -> raw(id, ActivityKind.PULL_REQUEST, "Pull request activity",
                    "Opened or updated a pull request.", repo, eventUrl(payload, "pull_request", repo), occurredAt, type);
            case "IssuesEvent" -> raw(id, ActivityKind.ISSUE, "Issue activity",
                    "Opened or updated an issue.", repo, eventUrl(payload, "issue", repo), occurredAt, type);
            case "PullRequestReviewEvent", "PullRequestReviewCommentEvent" -> raw(id, ActivityKind.PULL_REQUEST,
                    "Review activity", "Reviewed or commented on a pull request.", repo,
                    eventUrl(payload, "pull_request", repo), occurredAt, type);
            default -> null;
        };
    }

    private static RawActivity raw(String id, String type, String title, String desc, String repo, String url,
                                   Instant ts, String eventType) {
        return new RawActivity(id, "github", type, title, desc, repo, url, ts, meta("eventType", eventType),
                List.of("github"));
    }

    private static List<RawActivity> dedupe(List<RawActivity> items) {
        var seen = new java.util.HashSet<String>(items.size());
        List<RawActivity> out = new ArrayList<>(items.size());
        for (RawActivity it : items) {
            String key = it.type() + "|" + it.url() + "|" + DateTimeFormatter.ISO_INSTANT.format(it.timestamp());
            if (seen.add(key)) {
                out.add(it);
            }
        }
        return out;
    }

    // ---- http helpers ------------------------------------------------------

    private static HttpRequest get(String url, String token) {
        return HttpRequest.newBuilder(URI.create(url))
                .timeout(REQUEST_TIMEOUT)
                .header("Accept", "application/vnd.github+json")
                .header("Authorization", "Bearer " + token.trim())
                .header("X-GitHub-Api-Version", "2022-11-28")
                .header("User-Agent", "Katha")
                .GET().build();
    }

    private HttpResponse<String> send(HttpRequest req) {
        return send(req, REQUEST_TIMEOUT);
    }

    private HttpResponse<String> send(HttpRequest req, Duration timeout) {
        try {
            return http.send(req, HttpResponse.BodyHandlers.ofString());
        } catch (java.net.http.HttpTimeoutException e) {
            throw new SourceException(SourceException.Code.NETWORK_ERROR,
                    "I couldn't reach GitHub. Check your internet connection.", e.getMessage());
        } catch (java.io.IOException e) {
            throw new SourceException(SourceException.Code.NETWORK_ERROR,
                    "I couldn't reach GitHub. Check your internet connection.", e.getMessage());
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new SourceException(SourceException.Code.UNKNOWN, "GitHub request interrupted.", e.getMessage());
        }
    }

    private static void mapStatusToError(HttpResponse<String> res) {
        int sc = res.statusCode();
        if (sc == 401) {
            throw new SourceException(SourceException.Code.BAD_CREDENTIALS,
                    "That token didn't work. Check that it was copied correctly.");
        }
        if (sc == 403 || sc == 429) {
            throw new SourceException(SourceException.Code.RATE_LIMITED, "GitHub asked us to slow down. Try again later.");
        }
        if (sc >= 200 && sc <= 299) {
            return;
        }
        String body = res.body() == null ? "" : res.body();
        throw new SourceException(SourceException.Code.UNKNOWN, "GitHub request failed.",
                body.substring(0, Math.min(body.length(), 2048)).trim());
    }

    private static Map<String, Object> meta(Object... kv) {
        Map<String, Object> m = new LinkedHashMap<>();
        for (int i = 0; i + 1 < kv.length; i += 2) {
            m.put(String.valueOf(kv[i]), kv[i + 1]);
        }
        return m;
    }

    private static String enc(String s) {
        return URLEncoder.encode(s, StandardCharsets.UTF_8);
    }

    private static Instant parseInstant(String s) {
        if (s == null || s.isBlank()) {
            return null;
        }
        try {
            return Instant.parse(s);
        } catch (Exception e) {
            return null;
        }
    }

    private static String repoFromUrl(String repositoryUrl) {
        String[] parts = repositoryUrl.split("/repos/", 2);
        return parts.length == 2 ? parts[1] : "";
    }

    private static String repoUrl(String repo) {
        return "https://github.com/" + repo;
    }

    private static String eventUrl(JsonNode payload, String key, String repo) {
        JsonNode obj = payload.path(key);
        if (obj.isObject()) {
            String url = obj.path("html_url").asString("");
            if (!url.isEmpty()) {
                return url;
            }
        }
        return repoUrl(repo);
    }
}
