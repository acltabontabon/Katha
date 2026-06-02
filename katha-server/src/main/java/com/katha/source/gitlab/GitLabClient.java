package com.katha.source.gitlab;

import com.katha.domain.ActivityKind;
import com.katha.domain.RawActivity;
import com.katha.domain.TimeRange;
import com.katha.source.ConnectionStatus;
import com.katha.source.SourceException;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;
import org.springframework.stereotype.Component;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;

/**
 * GitLab source client (REST v4, PRIVATE-TOKEN auth). Ports the essentials of Go
 * {@code internal/source/gitlab}: token verification with scope/project-access checks and project
 * discovery, plus a functional activity fetch (commits in range + optional MRs/issues), with commits
 * filtered to the authenticated user by author email (and configured aliases).
 *
 * <p>Simplified vs. the Go provider: the GitLab Events API path and verbose fetch diagnostics are
 * omitted; commit/MR/issue range queries cover the same data for chapter generation.
 */
@Component
public class GitLabClient {

    private static final int MAX_PROJECTS_TO_SCAN = 20;
    private static final int MAX_PAGES = 3;
    private static final int DISCOVER_PER_PAGE = 100;
    private static final int ACTIVITY_PER_PAGE = 50;
    private static final Duration TIMEOUT = Duration.ofSeconds(25);

    private final ObjectMapper mapper;
    private final HttpClient http = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(10)).build();

    public GitLabClient(ObjectMapper mapper) {
        this.mapper = mapper;
    }

    public record CurrentUser(int id, String username, String name, String email, String publicEmail, String webUrl) {
    }

    public record FetchResult(List<RawActivity> activities, int repoCount, String host) {
    }

    // ---- verification ------------------------------------------------------

    public ConnectionStatus verify(GitLabConfig cfg) {
        String token = trim(cfg.token());
        if (token.isEmpty()) {
            return ConnectionStatus.fail("GitLab token is not set.");
        }
        String base;
        try {
            base = normalizeBaseUrl(cfg.baseUrl());
        } catch (IllegalArgumentException e) {
            return ConnectionStatus.fail("Enter a valid GitLab host, e.g. https://gitlab.com");
        }
        String apiBase = apiBase(base);

        JsonNode user;
        try {
            user = getJson(apiBase, "/user", token);
        } catch (SourceException e) {
            if (e.code() == SourceException.Code.BAD_CREDENTIALS) {
                return ConnectionStatus.fail("That GitLab token didn't work. Check that it was copied correctly.");
            }
            if (e.code() == SourceException.Code.NETWORK_ERROR) {
                return ConnectionStatus.fail("I couldn't reach GitLab. Check the host and your connection.");
            }
            return ConnectionStatus.fail("Couldn't verify GitLab token.");
        }

        String scope = trim(cfg.scope());
        if (GitLabConfig.SCOPE_GROUP.equals(scope)) {
            if (trim(cfg.groupPath()).isEmpty()) {
                return ConnectionStatus.fail("Group path is required.");
            }
            try {
                getJson(apiBase, "/groups/" + encodePath(cfg.groupPath()), token);
            } catch (SourceException e) {
                return ConnectionStatus.fail("I couldn't access that group. Check the path and token scope.");
            }
        } else if (GitLabConfig.SCOPE_PROJECTS.equals(scope)) {
            if (cfg.projectPaths() == null || cfg.projectPaths().isEmpty()) {
                return ConnectionStatus.fail("At least one project path is required.");
            }
            int failed = 0;
            for (String raw : cfg.projectPaths()) {
                if (trim(raw).isEmpty()) {
                    continue;
                }
                try {
                    getJson(apiBase, "/projects/" + encodePath(raw), token);
                } catch (SourceException e) {
                    failed++;
                }
            }
            if (failed > 0) {
                return ConnectionStatus.fail("One or more project paths couldn't be accessed.");
            }
        }

        List<JsonNode> projects = discoverProjects(apiBase, token, cfg);
        return new ConnectionStatus(true, "Connected to GitLab.",
                user.path("username").asString(""), user.path("avatar_url").asString(""),
                projects.size(), "");
    }

    // ---- activity fetch ----------------------------------------------------

    public FetchResult fetchActivity(GitLabConfig cfg, TimeRange tr) {
        String token = trim(cfg.token());
        if (token.isEmpty()) {
            throw new SourceException(SourceException.Code.BAD_CREDENTIALS, "GitLab token is not set.");
        }
        String base = normalizeBaseUrl(cfg.baseUrl());
        String apiBase = apiBase(base);

        JsonNode ur = getJson(apiBase, "/user", token);
        CurrentUser me = new CurrentUser(ur.path("id").asInt(0), ur.path("username").asString(""),
                ur.path("name").asString(""), ur.path("email").asString(""),
                ur.path("public_email").asString(""), ur.path("web_url").asString(""));
        Set<String> ownEmails = ownedEmails(me, cfg.commitEmailAliases());

        List<JsonNode> projects = discoverProjects(apiBase, token, cfg);
        List<RawActivity> activities = new ArrayList<>();
        Set<String> seenCommits = new HashSet<>();

        String since = com.katha.domain.RangeFormatting.rfc3339(tr.from());
        String until = com.katha.domain.RangeFormatting.rfc3339(tr.to());

        for (JsonNode proj : projects) {
            String pid = String.valueOf(proj.path("id").asInt(0));
            String repoFull = proj.path("path_with_namespace").asString("");
            String webUrl = proj.path("web_url").asString("");

            for (JsonNode c : pagedGet(apiBase, "/projects/" + pid + "/repository/commits", token,
                    Map.of("since", since, "until", until, "per_page", String.valueOf(ACTIVITY_PER_PAGE)))) {
                String email = c.path("author_email").asString("").toLowerCase(Locale.ROOT);
                String committer = c.path("committer_email").asString("").toLowerCase(Locale.ROOT);
                if (!ownEmails.isEmpty() && !ownEmails.contains(email) && !ownEmails.contains(committer)) {
                    continue;
                }
                String id = c.path("id").asString("");
                if (!seenCommits.add(repoFull + "|" + id)) {
                    continue;
                }
                Instant ts = parseInstant(c.path("committed_date").asString(c.path("created_at").asString("")));
                activities.add(new RawActivity("commit-" + repoFull + "-" + id, "gitlab", ActivityKind.COMMIT,
                        c.path("title").asString(firstLine(c.path("message").asString(""))), "Authored commit.",
                        repoFull, c.path("web_url").asString(webUrl), ts,
                        meta("sha", c.path("short_id").asString(""), "origin", "gitlab_commits"), List.of("gitlab")));
            }

            if (cfg.includeMergeRequests()) {
                for (JsonNode mr : pagedGet(apiBase, "/projects/" + pid + "/merge_requests", token,
                        Map.of("updated_after", since, "updated_before", until, "scope", "all",
                                "per_page", String.valueOf(ACTIVITY_PER_PAGE)))) {
                    if (mr.path("author").path("id").asInt(-1) != me.id()) {
                        continue;
                    }
                    activities.add(new RawActivity("mr-" + repoFull + "-" + mr.path("iid").asInt(0), "gitlab",
                            ActivityKind.PULL_REQUEST, mr.path("title").asString(""),
                            "Opened or updated a merge request.", repoFull, mr.path("web_url").asString(webUrl),
                            parseInstant(mr.path("updated_at").asString("")),
                            meta("state", mr.path("state").asString(""), "origin", "gitlab_mr"), List.of("gitlab")));
                }
            }
            if (cfg.includeIssues()) {
                for (JsonNode iss : pagedGet(apiBase, "/projects/" + pid + "/issues", token,
                        Map.of("updated_after", since, "updated_before", until, "scope", "all",
                                "per_page", String.valueOf(ACTIVITY_PER_PAGE)))) {
                    if (iss.path("author").path("id").asInt(-1) != me.id()) {
                        continue;
                    }
                    activities.add(new RawActivity("issue-" + repoFull + "-" + iss.path("iid").asInt(0), "gitlab",
                            ActivityKind.ISSUE, iss.path("title").asString(""), "Opened or updated an issue.",
                            repoFull, iss.path("web_url").asString(webUrl),
                            parseInstant(iss.path("updated_at").asString("")),
                            meta("state", iss.path("state").asString(""), "origin", "gitlab_issue"), List.of("gitlab")));
                }
            }

            // Events API: captures push/MR/issue/note activity owned by the user (supplements the
            // commit/MR/issue range queries above). Ports Go internal/source/gitlab/events.go.
            for (JsonNode ev : pagedGet(apiBase, "/projects/" + pid + "/events", token,
                    Map.of("after", eventDate(tr.from(), -1), "before", eventDate(tr.to(), 1),
                            "per_page", String.valueOf(ACTIVITY_PER_PAGE)))) {
                if (ev.path("author_id").asInt(0) != me.id() || me.id() == 0) {
                    continue;
                }
                Instant ts = parseInstant(ev.path("created_at").asString(""));
                if (ts.equals(Instant.EPOCH) || ts.isBefore(tr.from()) || ts.isAfter(tr.to())) {
                    continue;
                }
                RawActivity a = eventToRaw(ev, repoFull, webUrl, ts);
                if (a != null) {
                    activities.add(a);
                }
            }
        }
        // Dedup across all sources (events may restate commits/MRs/issues) by type+url+timestamp.
        Set<String> seen = new HashSet<>();
        activities.removeIf(a -> !seen.add(a.type() + "|" + a.url() + "|" + a.timestamp()));
        activities.sort((a, b) -> a.timestamp().compareTo(b.timestamp()));
        if (activities.isEmpty()) {
            throw new SourceException(SourceException.Code.NO_ACTIVITY,
                    "GitLab is connected, but I couldn't find your activity for this range.");
        }
        return new FetchResult(activities, projects.size(), hostFromBase(base));
    }

    // ---- events mapping (port of events.go eventToRaw) ---------------------

    private static RawActivity eventToRaw(JsonNode ev, String repoFull, String projectWebUrl, Instant ts) {
        String action = ev.path("action_name").asString("").trim().toLowerCase(Locale.ROOT);
        String targetType = ev.path("target_type").asString("").trim();
        int targetIid = ev.path("target_iid").asInt(0);
        String displayRepo = ev.path("target_title").asString("").trim();
        if (displayRepo.isEmpty()) {
            displayRepo = repoFull;
        }
        String base = projectWebUrl == null ? "" : projectWebUrl.trim();
        while (base.endsWith("/")) {
            base = base.substring(0, base.length() - 1);
        }
        long id = ev.path("id").asLong(0);
        JsonNode push = ev.path("push_data");
        boolean pushLike = !action.isEmpty() && (action.equals("pushed") || action.contains("push"));

        if (push.isObject() && pushLike) {
            String title = push.path("commit_title").asString("").trim();
            String ref = push.path("ref").asString("");
            if (title.isEmpty()) {
                title = !ref.isEmpty() ? "Push to " + ref : "Push";
            }
            String sha = push.path("commit_to").asString("").trim();
            String web = !sha.isEmpty() && !base.isEmpty() ? base + "/-/commit/" + sha
                    : (!base.isEmpty() ? base + "/-/commits" : "");
            return new RawActivity("gl-ev-push-" + id, "gitlab", ActivityKind.COMMIT, title,
                    ev.path("action_name").asString(""), displayRepo, web, ts, meta("origin", "gitlab_event"),
                    List.of("gitlab"));
        }
        if (targetType.equals("MergeRequest")) {
            String title = ev.path("target_title").asString("").trim();
            if (title.isEmpty()) {
                title = targetIid > 0 ? "Merge request !" + targetIid : "Merge request activity";
            }
            String web = !base.isEmpty() && targetIid > 0 ? base + "/-/merge_requests/" + targetIid : "";
            return new RawActivity("gl-ev-mr-" + repoFull + "-" + targetIid + "-" + id, "gitlab",
                    ActivityKind.PULL_REQUEST, title, "Merge request activity: " + ev.path("action_name").asString(""),
                    displayRepo, web, ts, meta("origin", "gitlab_event"), List.of("gitlab"));
        }
        if (targetType.equals("Issue") && targetIid > 0) {
            String title = ev.path("target_title").asString("").trim();
            if (title.isEmpty()) {
                title = "Issue #" + targetIid;
            }
            String web = !base.isEmpty() ? base + "/-/issues/" + targetIid : "";
            return new RawActivity("gl-ev-issue-" + repoFull + "-" + targetIid + "-" + id, "gitlab",
                    ActivityKind.ISSUE, title, "Issue activity: " + ev.path("action_name").asString(""),
                    displayRepo, web, ts, meta("origin", "gitlab_event"), List.of("gitlab"));
        }
        // Other event types (notes, generic) are not material enough to surface on their own.
        return null;
    }

    private static String eventDate(Instant t, int dayDelta) {
        return java.time.format.DateTimeFormatter.ISO_LOCAL_DATE.withZone(java.time.ZoneOffset.UTC)
                .format(t.plus(dayDelta, java.time.temporal.ChronoUnit.DAYS));
    }

    // ---- discovery ---------------------------------------------------------

    private List<JsonNode> discoverProjects(String apiBase, String token, GitLabConfig cfg) {
        List<JsonNode> out = new ArrayList<>();
        String scope = trim(cfg.scope());
        switch (scope) {
            case GitLabConfig.SCOPE_GROUP -> {
                String gpath = encodePath(cfg.groupPath());
                for (int page = 1; page <= MAX_PAGES && out.size() < MAX_PROJECTS_TO_SCAN; page++) {
                    JsonNode batch = getJson(apiBase, "/groups/" + gpath + "/projects?include_subgroups=true&per_page="
                            + DISCOVER_PER_PAGE + "&page=" + page, token);
                    int added = collectProjects(batch, cfg.includeArchived(), out);
                    if (added < DISCOVER_PER_PAGE) {
                        break;
                    }
                }
            }
            case GitLabConfig.SCOPE_PROJECTS -> {
                for (String raw : cfg.projectPaths()) {
                    if (trim(raw).isEmpty() || out.size() >= MAX_PROJECTS_TO_SCAN) {
                        continue;
                    }
                    try {
                        JsonNode proj = getJson(apiBase, "/projects/" + encodePath(raw), token);
                        if (cfg.includeArchived() || !proj.path("archived").asBoolean(false)) {
                            out.add(proj);
                        }
                    } catch (SourceException ignored) {
                        // partial failure; skip
                    }
                }
            }
            default -> {
                for (int page = 1; page <= MAX_PAGES && out.size() < MAX_PROJECTS_TO_SCAN; page++) {
                    JsonNode batch = getJson(apiBase, "/projects?membership=true&simple=true&order_by=last_activity_at"
                            + "&sort=desc&per_page=" + DISCOVER_PER_PAGE + "&page=" + page, token);
                    int added = collectProjects(batch, cfg.includeArchived(), out);
                    if (added < DISCOVER_PER_PAGE) {
                        break;
                    }
                }
            }
        }
        return out;
    }

    private static int collectProjects(JsonNode batch, boolean includeArchived, List<JsonNode> out) {
        if (!batch.isArray()) {
            return 0;
        }
        int seen = 0;
        for (JsonNode proj : batch) {
            seen++;
            if (!includeArchived && proj.path("archived").asBoolean(false)) {
                continue;
            }
            if (out.size() < MAX_PROJECTS_TO_SCAN) {
                out.add(proj);
            }
        }
        return seen;
    }

    private static Set<String> ownedEmails(CurrentUser me, List<String> aliases) {
        Set<String> s = new HashSet<>();
        for (String e : List.of(me.email(), me.publicEmail())) {
            if (e != null && !e.isBlank()) {
                s.add(e.toLowerCase(Locale.ROOT));
            }
        }
        if (aliases != null) {
            for (String a : aliases) {
                if (a != null && !a.isBlank()) {
                    s.add(a.trim().toLowerCase(Locale.ROOT));
                }
            }
        }
        return s;
    }

    // ---- http --------------------------------------------------------------

    private List<JsonNode> pagedGet(String apiBase, String path, String token, Map<String, String> query) {
        StringBuilder qs = new StringBuilder();
        query.forEach((k, v) -> qs.append(qs.isEmpty() ? "?" : "&").append(k).append('=').append(enc(v)));
        List<JsonNode> out = new ArrayList<>();
        for (int page = 1; page <= MAX_PAGES; page++) {
            JsonNode arr = getJson(apiBase, path + qs + "&page=" + page, token);
            if (!arr.isArray() || arr.isEmpty()) {
                break;
            }
            arr.forEach(out::add);
            if (arr.size() < ACTIVITY_PER_PAGE) {
                break;
            }
        }
        return out;
    }

    private JsonNode getJson(String apiBase, String path, String token) {
        HttpRequest req = HttpRequest.newBuilder(URI.create(apiBase + path))
                .timeout(TIMEOUT)
                .header("PRIVATE-TOKEN", token)
                .header("User-Agent", "Katha")
                .header("Accept", "application/json")
                .GET().build();
        HttpResponse<String> res;
        try {
            res = http.send(req, HttpResponse.BodyHandlers.ofString());
        } catch (java.io.IOException e) {
            throw new SourceException(SourceException.Code.NETWORK_ERROR, "Couldn't reach GitLab.", e.getMessage());
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new SourceException(SourceException.Code.UNKNOWN, "GitLab request interrupted.", e.getMessage());
        }
        int sc = res.statusCode();
        if (sc == 429) {
            throw new SourceException(SourceException.Code.RATE_LIMITED, "GitLab asked us to slow down. Try again later.");
        }
        if (sc == 401 || (sc == 403 && res.body() != null && res.body().toLowerCase(Locale.ROOT).contains("invalid"))) {
            throw new SourceException(SourceException.Code.BAD_CREDENTIALS, "GitLab token is invalid.");
        }
        if (sc < 200 || sc > 299) {
            String body = res.body() == null ? "" : res.body();
            throw new SourceException(SourceException.Code.UNKNOWN, "GitLab http " + sc,
                    body.substring(0, Math.min(body.length(), 512)));
        }
        try {
            return mapper.readTree(res.body() == null || res.body().isBlank() ? "{}" : res.body());
        } catch (Exception e) {
            throw new SourceException(SourceException.Code.UNKNOWN, "Couldn't parse GitLab response.", e.getMessage());
        }
    }

    // ---- url helpers (port of gitlab/url.go) -------------------------------

    static String normalizeBaseUrl(String raw) {
        String s = raw == null ? "" : raw.trim();
        while (s.endsWith("/")) {
            s = s.substring(0, s.length() - 1);
        }
        if (s.isEmpty()) {
            throw new IllegalArgumentException("empty host");
        }
        URI u;
        try {
            u = URI.create(s);
        } catch (Exception e) {
            throw new IllegalArgumentException("bad host");
        }
        String scheme = u.getScheme();
        String host = u.getHost();
        if (scheme == null || host == null || (!scheme.equals("https") && !scheme.equals("http"))) {
            throw new IllegalArgumentException("bad host");
        }
        return scheme + "://" + host;
    }

    static String apiBase(String base) {
        String b = base.trim();
        while (b.endsWith("/")) {
            b = b.substring(0, b.length() - 1);
        }
        return b + "/api/v4";
    }

    static String encodePath(String path) {
        String p = path.trim();
        while (p.startsWith("/")) {
            p = p.substring(1);
        }
        while (p.endsWith("/")) {
            p = p.substring(0, p.length() - 1);
        }
        return enc(p);
    }

    static String hostFromBase(String base) {
        String b = base.trim();
        while (b.endsWith("/")) {
            b = b.substring(0, b.length() - 1);
        }
        if (b.startsWith("https://")) {
            return b.substring("https://".length());
        }
        if (b.startsWith("http://")) {
            return b.substring("http://".length());
        }
        return b;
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

    private static String trim(String s) {
        return s == null ? "" : s.trim();
    }

    private static String firstLine(String s) {
        if (s == null) {
            return "";
        }
        int i = s.indexOf('\n');
        return (i >= 0 ? s.substring(0, i) : s).trim();
    }

    private static Instant parseInstant(String s) {
        if (s == null || s.isBlank()) {
            return Instant.EPOCH;
        }
        try {
            return Instant.parse(s);
        } catch (Exception e) {
            try {
                return java.time.OffsetDateTime.parse(s).toInstant();
            } catch (Exception e2) {
                return Instant.EPOCH;
            }
        }
    }
}
