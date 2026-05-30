package com.katha.source;

import com.katha.domain.ActivityKind;
import com.katha.domain.RawActivity;
import com.katha.domain.TimeRange;
import java.time.Duration;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Random;
import org.springframework.stereotype.Component;

/**
 * Dev-only synthetic activity provider, used when {@code WriteKatha} is called with a mock theme (no
 * source connected). Produces deterministic, plausible commits/PRs/issues across a few repos so the
 * generation pipeline can be exercised without GitHub/GitLab credentials. A compact reimagining of
 * Go {@code internal/activity/mock} — distributions differ, intent is the same.
 */
@Component
public class MockActivityProvider {

    private static final List<String> REPOS = List.of("acme/katha-app", "acme/pragmata", "acme/loan-service");

    private static final Map<String, List<String>> THEME_COMMITS = Map.of(
            "feature-heavy", List.of("add chapter export to markdown", "implement source provider toggle",
                    "wire settings drawer to backend", "add weekly range presets", "introduce SSE progress stream"),
            "bug-fixing", List.of("fix null token on first run", "handle 429 from GitHub search",
                    "fix WAL lock on concurrent save", "guard against empty material", "fix timezone drift in range label"),
            "refactor-cleanup", List.of("extract material builder", "collapse domain and dto layers",
                    "rename writer service", "drop unused activity provider", "tidy prompt assembly"),
            "chaotic-incident", List.of("revert bad migration on loan-service", "hotfix prod keychain read",
                    "patch SFTP retry storm", "roll back feature flag", "fix cascading retry in pipeline"),
            "balanced", List.of("tighten chapter prompt", "add GitLab ownership filter", "fix archive sort order",
                    "update README for Spring Boot", "improve Ollama probe"));

    public List<RawActivity> fetch(TimeRange range, String theme) {
        String t = theme == null || theme.isBlank() ? "balanced" : theme.trim().toLowerCase(Locale.ROOT);
        List<String> commitPool = THEME_COMMITS.getOrDefault(t, THEME_COMMITS.get("balanced"));
        long seed = (range.from().getEpochSecond() * 31 + range.to().getEpochSecond()) ^ t.hashCode();
        Random rng = new Random(seed);

        long days = Math.max(1, Duration.between(range.from(), range.to()).toDays() + 1);
        List<RawActivity> out = new ArrayList<>();
        int id = 1;
        for (long d = 0; d < days; d++) {
            Instant dayStart = range.from().plus(d, ChronoUnit.DAYS);
            if (dayStart.isAfter(range.to())) {
                break;
            }
            int events = 1 + rng.nextInt(5);
            for (int i = 0; i < events; i++) {
                String repo = REPOS.get(rng.nextInt(REPOS.size()));
                Instant ts = dayStart.plus(rng.nextInt(8) + 1, ChronoUnit.HOURS);
                if (ts.isAfter(range.to())) {
                    ts = range.to();
                }
                int roll = rng.nextInt(100);
                if (roll < 65) {
                    String msg = commitPool.get(rng.nextInt(commitPool.size()));
                    out.add(raw(id++, ActivityKind.COMMIT, msg, "Authored commit.", repo, ts));
                } else if (roll < 85) {
                    out.add(raw(id++, ActivityKind.PULL_REQUEST, "PR: " + commitPool.get(rng.nextInt(commitPool.size())),
                            "Opened or updated a pull request.", repo, ts));
                } else {
                    out.add(raw(id++, ActivityKind.ISSUE, "Issue: " + commitPool.get(rng.nextInt(commitPool.size())),
                            "Opened or updated an issue.", repo, ts));
                }
            }
        }
        out.sort((a, b) -> a.timestamp().compareTo(b.timestamp()));
        return out;
    }

    private static RawActivity raw(int id, String type, String title, String desc, String repo, Instant ts) {
        return new RawActivity("mock-" + id, "mock", type, title, desc, repo,
                "https://example.com/" + repo, ts, Map.of("origin", "mock"), List.of("mock"));
    }
}
