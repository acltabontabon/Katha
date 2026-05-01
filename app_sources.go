package main

import (
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"Katha/internal/domain"
	intgithub "Katha/internal/integration/github"
	"Katha/internal/source"
	srcgitlab "Katha/internal/source/gitlab"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) anySourceConnected() bool {
	return a.settings.GitHubConnected || a.settings.GitLabConnected
}

// resolveActiveSourceProvider returns the configured active provider id ("github" | "gitlab").
func (a *App) resolveActiveSourceProvider() string {
	if p := strings.TrimSpace(a.settings.ActiveSourceProvider); p != "" {
		return p
	}
	a.ensureActiveProviderDefaults()
	return strings.TrimSpace(a.settings.ActiveSourceProvider)
}

func mapGitLabScopeSetting(s string) source.GitLabScope {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case string(source.GitLabScopeGroup):
		return source.GitLabScopeGroup
	case string(source.GitLabScopeProjects):
		return source.GitLabScopeProjects
	default:
		return source.GitLabScopeUser
	}
}

func parseCommitEmailAliasesMultiline(block string) []string {
	var out []string
	for _, line := range strings.Split(block, "\n") {
		e := strings.TrimSpace(strings.ToLower(line))
		if e != "" {
			out = append(out, e)
		}
	}
	return out
}

func parseProjectPathsMultiline(block string) []string {
	var out []string
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		for _, part := range strings.Split(line, ",") {
			p := strings.TrimSpace(part)
			if p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func hintsFromNormalized(n *source.NormalizedActivityResult) []domain.RepoInventoryHint {
	if n == nil || len(n.Repositories) == 0 {
		return nil
	}
	out := make([]domain.RepoInventoryHint, 0, len(n.Repositories))
	for _, r := range n.Repositories {
		out = append(out, domain.RepoInventoryHint{
			RepoFullName:     r.FullName,
			DetectedThemes:   append([]string(nil), r.DetectedThemes...),
			StrongestSignals: append([]string(nil), r.StrongestSignals...),
			ActivityScore:    r.ActivityScore,
		})
	}
	return out
}

func activitySummaryFromNormalized(n *source.NormalizedActivityResult) ActivitySummaryDTO {
	if n == nil {
		return ActivitySummaryDTO{}
	}
	s := ActivitySummaryDTO{
		CommitCount:        n.Counts.Commits,
		PullRequestCount:   n.Counts.PullRequests,
		IssueCount:         n.Counts.Issues,
		RepositoryCount:    n.Counts.Repositories,
		SkippedRepoCount:   len(n.PartialFailures),
		HasPartialFailures: len(n.PartialFailures) > 0,
	}
	for _, pf := range n.PartialFailures {
		d := pf.Resource
		if strings.TrimSpace(pf.Reason) != "" {
			d += ": " + pf.Reason
		}
		s.SkippedRepoDetails = append(s.SkippedRepoDetails, d)
	}
	if s.HasPartialFailures {
		s.UserMessage = fmt.Sprintf("I couldn't read %d repositories or resources. The rest were processed.", s.SkippedRepoCount)
		s.Details = strings.Join(s.SkippedRepoDetails, "\n")
	}
	if n.GitLabOwnership != nil {
		if own := srcgitlab.OwnershipDetailsParagraph(n.GitLabOwnership); own != "" {
			if s.Details != "" {
				s.Details += "\n\n"
			}
			s.Details += own
		}
	}
	return s
}

func (a *App) chapterSourceMetadata(providerID string, n *source.NormalizedActivityResult) domain.SourceMetadata {
	meta := domain.SourceMetadata{Provider: providerID}
	if providerID == source.IDGitLab {
		meta.Scope = strings.TrimSpace(a.settings.GitLabScope)
		if n != nil && strings.TrimSpace(n.Host) != "" {
			meta.Host = n.Host
		} else {
			meta.Host = gitLabHostForDisplay(a.settings.GitLabHost)
		}
		return meta
	}
	if n != nil && strings.TrimSpace(n.Host) != "" {
		meta.Host = n.Host
	} else {
		meta.Host = "github.com"
	}
	return meta
}

func gitLabHostForDisplay(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "gitlab.com"
	}
	raw = strings.TrimRight(raw, "/")
	raw = strings.TrimPrefix(raw, "https://")
	raw = strings.TrimPrefix(raw, "http://")
	return raw
}

func (a *App) buildSourceConfig(providerID string) (source.Config, error) {
	switch providerID {
	case source.IDGitHub:
		tok, err := a.credentialStore.GetGitHubToken(a.ctx)
		if err != nil || strings.TrimSpace(tok) == "" {
			return source.Config{}, errors.New("GITHUB_AUTH_FAILED: Your GitHub token is missing. Reconnect GitHub to continue.")
		}
		return source.Config{Provider: source.IDGitHub, Token: strings.TrimSpace(tok)}, nil
	case source.IDGitLab:
		tok, err := a.credentialStore.GetSourceToken(a.ctx, source.IDGitLab)
		if err != nil || strings.TrimSpace(tok) == "" {
			return source.Config{}, errors.New("GITLAB_AUTH_FAILED: Your GitLab token is missing. Reconnect GitLab to continue.")
		}
		base := strings.TrimSpace(a.settings.GitLabHost)
		if base == "" {
			base = "https://gitlab.com"
		}
		gl := source.GitLabConfig{
			BaseURL:                 base,
			Token:                   strings.TrimSpace(tok),
			Scope:                   mapGitLabScopeSetting(a.settings.GitLabScope),
			GroupPath:               strings.TrimSpace(a.settings.GitLabGroupPath),
			ProjectPaths:            append([]string(nil), a.settings.GitLabProjectPaths...),
			IncludeArchived:         a.settings.GitLabIncludeArchived,
			IncludeMergeRequests:    !a.settings.GitLabSkipMergeRequests,
			IncludeIssues:           !a.settings.GitLabSkipIssues,
			IncludePersonalProjects: mapGitLabScopeSetting(a.settings.GitLabScope) == source.GitLabScopeUser,
			CommitEmailAliases:      parseCommitEmailAliasesMultiline(a.settings.GitLabCommitEmailAliases),
		}
		return source.Config{
			Provider: source.IDGitLab,
			Token:    gl.Token,
			GitLab:   gl,
		}, nil
	default:
		return source.Config{}, fmt.Errorf("unsupported source provider %q", providerID)
	}
}

func (a *App) mapFetchActivityError(providerID string, err error) error {
	if err == nil {
		return nil
	}
	if providerID == source.IDGitHub {
		var ghErr *intgithub.Error
		if errors.As(err, &ghErr) {
			switch ghErr.Code {
			case intgithub.ErrNoActivity:
				return errors.New("NO_GITHUB_ACTIVITY: GitHub is connected, but I couldn't find activity for this range.")
			case intgithub.ErrRateLimited:
				return errors.New("GITHUB_RATE_LIMIT: GitHub asked us to slow down. Try again later.")
			case intgithub.ErrBadCredentials:
				return errors.New("GITHUB_AUTH_FAILED: Your GitHub token is no longer valid. Reconnect GitHub to continue.")
			}
		}
		return err
	}
	if providerID == source.IDGitLab {
		if errors.Is(err, srcgitlab.ErrNoActivity) {
			return errors.New("NO_GITLAB_ACTIVITY: No recent activity detected for GitLab in this range.")
		}
		if errors.Is(err, srcgitlab.ErrNoOwnedGitLabActivity) {
			return errors.New("NO_GITLAB_OWNED_ACTIVITY: Katha found activity in these projects, but none of it was clearly authored by your GitLab identity.")
		}
		if errors.Is(err, srcgitlab.ErrAuth) {
			return errors.New("GITLAB_AUTH_FAILED: Your GitLab token is no longer valid. Reconnect GitLab to continue.")
		}
		if errors.Is(err, srcgitlab.ErrRateLimited) {
			return errors.New("GITLAB_RATE_LIMIT: GitLab asked us to slow down. Try again later.")
		}
		return err
	}
	return err
}

func (a *App) generationSourceDisplayName() string {
	switch a.resolveActiveSourceProvider() {
	case source.IDGitLab:
		return "GitLab"
	case source.IDGitHub:
		return "GitHub"
	default:
		return "source"
	}
}

func (a *App) reconcileActiveProviderAfterDisconnect(disconnected string) {
	switch disconnected {
	case source.IDGitHub:
		if a.settings.GitLabConnected {
			a.settings.ActiveSourceProvider = source.IDGitLab
			return
		}
	case source.IDGitLab:
		if a.settings.GitHubConnected {
			a.settings.ActiveSourceProvider = source.IDGitHub
			return
		}
	}
	a.settings.ActiveSourceProvider = ""
}

// VerifyGitLabToken verifies a GitLab PAT and optional discovery scope (setup wizard).
func (a *App) VerifyGitLabToken(host, token, scope, groupPath, projectPathsCSV string, includeArchived, includeMRs, includeIssues bool, commitEmailAliases string) (GitLabVerificationDTO, error) {
	paths := parseProjectPathsMultiline(projectPathsCSV)
	gl := source.GitLabConfig{
		BaseURL:                 strings.TrimSpace(host),
		Token:                   strings.TrimSpace(token),
		Scope:                   mapGitLabScopeSetting(scope),
		GroupPath:               strings.TrimSpace(groupPath),
		ProjectPaths:            paths,
		IncludeArchived:         includeArchived,
		IncludeMergeRequests:    includeMRs,
		IncludeIssues:           includeIssues,
		IncludePersonalProjects: mapGitLabScopeSetting(scope) == source.GitLabScopeUser,
		CommitEmailAliases:      parseCommitEmailAliasesMultiline(commitEmailAliases),
	}
	if gl.Token == "" {
		return GitLabVerificationDTO{ErrorMessage: "GitLab token is required."}, nil
	}
	if strings.TrimSpace(gl.BaseURL) == "" {
		gl.BaseURL = "https://gitlab.com"
	}
	cfg := source.Config{
		Provider: source.IDGitLab,
		Token:    gl.Token,
		GitLab:   gl,
	}
	status, err := a.sourceGitLab.TestConnection(a.ctx, cfg)
	if err != nil {
		return GitLabVerificationDTO{
			Host:         gitLabHostForDisplay(gl.BaseURL),
			ErrorMessage: srcgitlab.FriendlyMessage(err),
			Details:      srcgitlab.RedactToken(err.Error()),
		}, nil
	}
	if status == nil || !status.OK {
		em := "Could not connect to GitLab."
		if status != nil && strings.TrimSpace(status.Message) != "" {
			em = status.Message
		}
		return GitLabVerificationDTO{
			Host:         gitLabHostForDisplay(gl.BaseURL),
			ErrorMessage: em,
			Details:      status.Details,
		}, nil
	}

	normalizedHost := gl.BaseURL
	if nb, err := srcgitlab.NormalizeBaseURL(gl.BaseURL); err == nil {
		normalizedHost = nb
	}

	if err := a.credentialStore.SaveSourceToken(a.ctx, source.IDGitLab, gl.Token); err != nil {
		return GitLabVerificationDTO{}, err
	}

	a.settings.GitLabConnected = true
	a.settings.GitLabHost = normalizedHost
	a.settings.GitLabUsername = status.Username
	a.settings.GitLabAvatarURL = status.AvatarURL
	a.settings.GitLabScope = strings.TrimSpace(scope)
	a.settings.GitLabGroupPath = strings.TrimSpace(groupPath)
	a.settings.GitLabProjectPaths = append([]string(nil), paths...)
	a.settings.GitLabIncludeArchived = includeArchived
	a.settings.GitLabSkipMergeRequests = !includeMRs
	a.settings.GitLabSkipIssues = !includeIssues
	a.settings.GitLabCommitEmailAliases = strings.TrimSpace(commitEmailAliases)
	a.settings.ActiveSourceProvider = source.IDGitLab

	if err := a.settingsStore.Save(a.ctx, a.settings); err != nil {
		return GitLabVerificationDTO{}, err
	}

	now := time.Now()
	q := source.ActivityQuery{RangeStart: now.AddDate(0, 0, -7), RangeEnd: now}
	sample := 0
	if res, ferr := a.sourceGitLab.FetchActivity(a.ctx, cfg, q); res != nil {
		sample = len(res.ToRawActivities())
		if ferr != nil && !errors.Is(ferr, srcgitlab.ErrNoActivity) && !errors.Is(ferr, srcgitlab.ErrNoOwnedGitLabActivity) {
			wailsruntime.LogWarningf(a.ctx, "GitLab sample fetch: %v", ferr)
		}
	}

	return GitLabVerificationDTO{
		Connected:               true,
		Host:                    gitLabHostForDisplay(normalizedHost),
		Username:                status.Username,
		AvatarURL:               status.AvatarURL,
		SampleActivityCount:     sample,
		AccessibleProjectsCount: status.AccessibleCount,
	}, nil
}

func (a *App) RemoveGitLabToken() error {
	_ = a.credentialStore.DeleteSourceToken(a.ctx, source.IDGitLab)
	a.settings.GitLabConnected = false
	a.settings.GitLabUsername = ""
	a.settings.GitLabAvatarURL = ""
	a.settings.GitLabHost = ""
	a.settings.GitLabScope = ""
	a.settings.GitLabGroupPath = ""
	a.settings.GitLabProjectPaths = nil
	a.settings.GitLabCommitEmailAliases = ""
	a.reconcileActiveProviderAfterDisconnect(source.IDGitLab)
	return a.settingsStore.Save(a.ctx, a.settings)
}

func (a *App) SetActiveSourceProvider(provider string) error {
	p := strings.ToLower(strings.TrimSpace(provider))
	switch p {
	case source.IDGitHub:
		if !a.settings.GitHubConnected {
			return errors.New("GitHub is not connected.")
		}
	case source.IDGitLab:
		if !a.settings.GitLabConnected {
			return errors.New("GitLab is not connected.")
		}
	default:
		return errors.New("unknown source provider")
	}
	a.settings.ActiveSourceProvider = p
	return a.settingsStore.Save(a.ctx, a.settings)
}

func (a *App) GetSourceProviderState() (SourceProviderStateDTO, error) {
	var configured []string
	if a.settings.GitHubConnected {
		configured = append(configured, source.IDGitHub)
	}
	if a.settings.GitLabConnected {
		configured = append(configured, source.IDGitLab)
	}
	active := strings.TrimSpace(a.settings.ActiveSourceProvider)
	if active == "" {
		active = a.resolveActiveSourceProvider()
	}
	return SourceProviderStateDTO{
		Active:                   active,
		Configured:               configured,
		GitHubConnected:          a.settings.GitHubConnected,
		GitLabConnected:          a.settings.GitLabConnected,
		GitLabHost:               a.settings.GitLabHost,
		GitLabScope:              a.settings.GitLabScope,
		GitLabGroupPath:          a.settings.GitLabGroupPath,
		GitLabProjectPaths:       append([]string(nil), a.settings.GitLabProjectPaths...),
		GitLabSkipMRs:            a.settings.GitLabSkipMergeRequests,
		GitLabSkipIssues:         a.settings.GitLabSkipIssues,
		GitLabIncludeArchived:    a.settings.GitLabIncludeArchived,
		GitLabCommitEmailAliases: a.settings.GitLabCommitEmailAliases,
	}, nil
}

func (a *App) OpenGitLabTokenSettings(host string) error {
	raw := strings.TrimSpace(host)
	if raw == "" {
		raw = "https://gitlab.com"
	}
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		u, _ = url.Parse("https://gitlab.com")
	}
	tokensURL := fmt.Sprintf("%s://%s/-/profile/personal_access_tokens", u.Scheme, u.Host)
	cmd := exec.CommandContext(a.ctx, "open", tokensURL)
	return cmd.Run()
}
