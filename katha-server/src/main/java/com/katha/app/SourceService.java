package com.katha.app;

import com.katha.domain.ActivityKind;
import com.katha.domain.RawActivity;
import com.katha.domain.SourceActivityCounts;
import com.katha.domain.TimeRange;
import com.katha.credentials.TokenStore;
import com.katha.dto.GitHubVerificationDTO;
import com.katha.dto.GitLabVerificationDTO;
import com.katha.dto.SourceProviderStateDTO;
import com.katha.source.MockActivityProvider;
import com.katha.source.SourceException;
import com.katha.source.github.GitHubClient;
import com.katha.source.gitlab.GitLabClient;
import com.katha.source.gitlab.GitLabConfig;
import com.katha.store.AppSettings;
import com.katha.store.FileSettingsStore;
import java.time.Instant;
import java.time.ZoneOffset;
import java.time.temporal.ChronoUnit;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import org.springframework.stereotype.Service;

/**
 * Source-provider orchestration: token verification (persisted to {@link TokenStore} + settings),
 * provider state, and the activity fetch that feeds generation. Picks the mock provider when a mock
 * theme is supplied, otherwise the active GitHub/GitLab provider.
 */
@Service
public class SourceService {

    private final GitHubClient gitHub;
    private final GitLabClient gitLab;
    private final MockActivityProvider mock;
    private final TokenStore tokens;
    private final FileSettingsStore settingsStore;

    public SourceService(GitHubClient gitHub, GitLabClient gitLab, MockActivityProvider mock,
                         TokenStore tokens, FileSettingsStore settingsStore) {
        this.gitHub = gitHub;
        this.gitLab = gitLab;
        this.mock = mock;
        this.tokens = tokens;
        this.settingsStore = settingsStore;
    }

    public record FetchOutcome(List<RawActivity> activities, String provider, String host, SourceActivityCounts counts) {
    }

    // ---- verification ------------------------------------------------------

    public GitHubVerificationDTO verifyGitHubToken(String token) {
        try {
            GitHubClient.Profile profile = gitHub.verifyToken(token);
            tokens.saveGitHubToken(token);
            AppSettings s = settingsStore.load();
            s.githubConnected = true;
            s.githubUsername = profile.username();
            s.githubAvatarUrl = profile.avatarUrl();
            if (s.activeSourceProvider == null || s.activeSourceProvider.isBlank()) {
                s.activeSourceProvider = "github";
            }
            settingsStore.save(s);
            return new GitHubVerificationDTO(true, profile.username(), profile.avatarUrl(), 0, 0, "", "");
        } catch (SourceException e) {
            return new GitHubVerificationDTO(false, "", "", 0, 0, e.getMessage(), e.details());
        }
    }

    public void removeGitHubToken() {
        tokens.deleteGitHubToken();
        AppSettings s = settingsStore.load();
        s.githubConnected = false;
        s.githubUsername = "";
        s.githubAvatarUrl = "";
        if ("github".equals(s.activeSourceProvider)) {
            s.activeSourceProvider = s.gitlabConnected ? "gitlab" : "";
        }
        settingsStore.save(s);
    }

    public GitLabVerificationDTO verifyGitLabToken(String host, String token, String scope, String groupPath,
                                                   String projectPathsCsv, boolean includeArchived,
                                                   boolean includeMrs, boolean includeIssues, String commitEmailAliases) {
        GitLabConfig cfg = new GitLabConfig(blankToDefault(host, "https://gitlab.com"), token, scope, groupPath,
                splitCsv(projectPathsCsv), includeArchived, includeMrs, includeIssues, splitLines(commitEmailAliases));
        var status = gitLab.verify(cfg);
        if (!status.ok()) {
            return new GitLabVerificationDTO(false, host, "", "", 0, 0, status.message(), status.details());
        }
        tokens.saveSourceToken("gitlab", token);
        AppSettings s = settingsStore.load();
        s.gitlabConnected = true;
        s.gitlabHost = cfg.baseUrl();
        s.gitlabUsername = status.username();
        s.gitlabAvatarUrl = status.avatarUrl();
        s.gitlabScope = scope;
        s.gitlabGroupPath = groupPath;
        s.gitlabProjectPaths = splitCsv(projectPathsCsv);
        s.gitlabIncludeArchived = includeArchived;
        s.gitlabSkipMergeRequests = !includeMrs;
        s.gitlabSkipIssues = !includeIssues;
        s.gitlabCommitEmailAliases = commitEmailAliases == null ? "" : commitEmailAliases;
        if (s.activeSourceProvider == null || s.activeSourceProvider.isBlank()) {
            s.activeSourceProvider = "gitlab";
        }
        settingsStore.save(s);
        return new GitLabVerificationDTO(true, cfg.baseUrl(), status.username(), status.avatarUrl(),
                0, status.accessibleCount(), "", "");
    }

    public void removeGitLabToken() {
        tokens.deleteSourceToken("gitlab");
        AppSettings s = settingsStore.load();
        s.gitlabConnected = false;
        s.gitlabUsername = "";
        s.gitlabAvatarUrl = "";
        if ("gitlab".equals(s.activeSourceProvider)) {
            s.activeSourceProvider = s.githubConnected ? "github" : "";
        }
        settingsStore.save(s);
    }

    public void setActiveSourceProvider(String providerId) {
        AppSettings s = settingsStore.load();
        s.activeSourceProvider = providerId == null ? "" : providerId.trim().toLowerCase();
        settingsStore.save(s);
    }

    public SourceProviderStateDTO getSourceProviderState() {
        AppSettings s = settingsStore.load();
        List<String> configured = new ArrayList<>();
        if (s.githubConnected) {
            configured.add("github");
        }
        if (s.gitlabConnected) {
            configured.add("gitlab");
        }
        return new SourceProviderStateDTO(
                s.activeSourceProvider == null ? "" : s.activeSourceProvider,
                configured, s.githubConnected, s.gitlabConnected,
                emptyToNull(s.gitlabHost), emptyToNull(s.gitlabScope), emptyToNull(s.gitlabGroupPath),
                s.gitlabProjectPaths, s.gitlabSkipMergeRequests, s.gitlabSkipIssues, s.gitlabIncludeArchived,
                emptyToNull(s.gitlabCommitEmailAliases));
    }

    // ---- activity fetch for generation -------------------------------------

    public FetchOutcome fetchForGeneration(TimeRange range, String mockTheme) {
        AppSettings s = settingsStore.load();
        if (mockTheme != null && !mockTheme.isBlank()) {
            List<RawActivity> acts = mock.fetch(range, mockTheme);
            String provider = blankToDefault(s.activeSourceProvider, "github");
            String host = "github".equals(provider) ? "github.com" : s.gitlabHost;
            return new FetchOutcome(acts, provider, host, count(acts));
        }
        String active = blankToDefault(s.activeSourceProvider, "github");
        if ("gitlab".equals(active)) {
            String token = tokens.getSourceToken("gitlab")
                    .orElseThrow(() -> new SourceException(SourceException.Code.BAD_CREDENTIALS, "GitLab is not connected."));
            GitLabConfig cfg = new GitLabConfig(blankToDefault(s.gitlabHost, "https://gitlab.com"), token,
                    s.gitlabScope, s.gitlabGroupPath, s.gitlabProjectPaths, s.gitlabIncludeArchived,
                    !s.gitlabSkipMergeRequests, !s.gitlabSkipIssues, splitLines(s.gitlabCommitEmailAliases));
            GitLabClient.FetchResult r = gitLab.fetchActivity(cfg, range);
            return new FetchOutcome(r.activities(), "gitlab", r.host(), count(r.activities()));
        }
        String token = tokens.getGitHubToken()
                .orElseThrow(() -> new SourceException(SourceException.Code.BAD_CREDENTIALS, "GitHub is not connected."));
        GitHubClient.FetchResult r = gitHub.fetchActivity(token, range);
        return new FetchOutcome(r.activities(), "github", "github.com", count(r.activities()));
    }

    private static SourceActivityCounts count(List<RawActivity> acts) {
        int commits = 0, prs = 0, issues = 0;
        Set<String> repos = new HashSet<>();
        for (RawActivity a : acts) {
            if (a.repo() != null && !a.repo().isBlank()) {
                repos.add(a.repo());
            }
            switch (a.type()) {
                case ActivityKind.COMMIT -> commits++;
                case ActivityKind.PULL_REQUEST -> prs++;
                case ActivityKind.ISSUE -> issues++;
                default -> { }
            }
        }
        return new SourceActivityCounts(acts.size(), commits, prs, issues, repos.size());
    }

    // ---- range helper ------------------------------------------------------

    /** Resolves the chapter range from preset + optional ISO bounds. */
    public static TimeRange resolveRange(String preset, String fromIso, String toIso) {
        Instant now = Instant.now();
        Instant from = parse(fromIso);
        Instant to = parse(toIso);
        String p = preset == null || preset.isBlank() ? "weekly" : preset.trim().toLowerCase();
        if (from == null || to == null) {
            to = now;
            from = switch (p) {
                case "monthly" -> now.minus(30, ChronoUnit.DAYS);
                case "ytd" -> Instant.now().atZone(ZoneOffset.UTC).toLocalDate().withDayOfYear(1)
                        .atStartOfDay(ZoneOffset.UTC).toInstant();
                default -> now.minus(7, ChronoUnit.DAYS);
            };
        }
        return new TimeRange(p, from, to);
    }

    private static Instant parse(String iso) {
        if (iso == null || iso.isBlank()) {
            return null;
        }
        try {
            return Instant.parse(iso);
        } catch (Exception e) {
            try {
                return java.time.OffsetDateTime.parse(iso).toInstant();
            } catch (Exception e2) {
                return null;
            }
        }
    }

    private static List<String> splitCsv(String csv) {
        List<String> out = new ArrayList<>();
        if (csv == null) {
            return out;
        }
        for (String part : csv.split(",")) {
            String t = part.trim();
            if (!t.isEmpty()) {
                out.add(t);
            }
        }
        return out;
    }

    private static List<String> splitLines(String text) {
        List<String> out = new ArrayList<>();
        if (text == null) {
            return out;
        }
        for (String line : text.split("\\r?\\n")) {
            String t = line.trim();
            if (!t.isEmpty()) {
                out.add(t);
            }
        }
        return out;
    }

    private static String blankToDefault(String s, String def) {
        return s == null || s.isBlank() ? def : s;
    }

    private static String emptyToNull(String s) {
        return s == null || s.isBlank() ? null : s;
    }
}
