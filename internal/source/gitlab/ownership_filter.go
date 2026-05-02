package gitlab

import (
	"fmt"
	"sort"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/source"
)

type mrRepoRow struct {
	repoFull string
	proj     projectResp
	mr       mrResp
}

type issueRepoRow struct {
	repoFull string
	proj     projectResp
	iss      issueResp
}

func identityEmailSet(u source.GitLabCurrentUser) map[string]struct{} {
	m := make(map[string]struct{})
	for _, e := range []string{u.Email, u.PublicEmail} {
		e = strings.TrimSpace(strings.ToLower(e))
		if e != "" {
			m[e] = struct{}{}
		}
	}
	return m
}

func aliasEmailSet(aliases []string) map[string]struct{} {
	m := make(map[string]struct{})
	for _, a := range aliases {
		a = strings.TrimSpace(strings.ToLower(a))
		if a != "" {
			m[a] = struct{}{}
		}
	}
	return m
}

// commitOwnershipOutcome classifies a commit for diagnostics counters.
func commitOwnershipOutcome(c source.NormalizedCommit, identity, aliases map[string]struct{}) (included, notMine, unknown bool) {
	ae := strings.TrimSpace(strings.ToLower(c.AuthorEmail))
	ce := strings.TrimSpace(strings.ToLower(c.CommitterEmail))
	if ae == "" && ce == "" {
		return false, false, true
	}
	match := func(em string) bool {
		if em == "" {
			return false
		}
		_, okI := identity[em]
		_, okA := aliases[em]
		return okI || okA
	}
	if match(ae) || match(ce) {
		return true, false, false
	}
	return false, true, false
}

func mrOwned(mr mrResp, userID int) bool {
	if userID == 0 {
		return false
	}
	if mr.Author.ID == 0 {
		return false
	}
	return mr.Author.ID == userID
}

func issueOwned(iss issueResp, userID int) bool {
	if userID == 0 {
		return false
	}
	if iss.Author.ID == 0 {
		return false
	}
	return iss.Author.ID == userID
}

func eventOwnedByUser(ev gitlabEvent, user source.GitLabCurrentUser) bool {
	if user.ID == 0 {
		return false
	}
	if ev.AuthorID == 0 {
		return false
	}
	return ev.AuthorID == user.ID
}

// OwnershipDetailsParagraph is appended to activity summary details (evidence), not the main story.
func OwnershipDetailsParagraph(d *source.GitLabOwnershipDiagnostics) string {
	if d == nil {
		return ""
	}
	var lines []string
	if d.FetchedCommits > 0 {
		lines = append(lines, fmt.Sprintf(
			"Katha found %d commit(s) from GitLab in this window; %d matched your GitLab identity.",
			d.FetchedCommits, d.IncludedCommits,
		))
	}
	if d.FetchedMRs > 0 {
		lines = append(lines, fmt.Sprintf(
			"Merge requests: fetched %d, included %d (excluded %d not authored by you).",
			d.FetchedMRs, d.IncludedMRs, d.ExcludedMRsNotMine,
		))
	}
	if d.FetchedIssues > 0 {
		lines = append(lines, fmt.Sprintf(
			"Issues: fetched %d, included %d (excluded %d not authored by you).",
			d.FetchedIssues, d.IncludedIssues, d.ExcludedIssuesNotMine,
		))
	}
	if d.FetchedRepos > 0 {
		lines = append(lines, fmt.Sprintf(
			"Projects scanned: %d; repositories with included activity: %d.",
			d.FetchedRepos, d.IncludedRepos,
		))
	}
	if d.ExcludedCommitsNotMine > 0 || d.ExcludedCommitsUnknownAuthor > 0 {
		lines = append(lines, fmt.Sprintf(
			"Commits excluded: %d not matching your email(s), %d with unknown author email.",
			d.ExcludedCommitsNotMine, d.ExcludedCommitsUnknownAuthor,
		))
	}
	if d.ExcludedEventsNotMine > 0 {
		lines = append(lines, fmt.Sprintf("Project/user events excluded (not authored by you): %d.", d.ExcludedEventsNotMine))
	}
	return strings.Join(lines, "\n")
}

func rebuildGitLabRepositories(out *source.NormalizedActivityResult, projects []projectResp) {
	byFull := make(map[string]projectResp, len(projects))
	for _, p := range projects {
		byFull[p.PathWithNamespace] = p
	}
	m := make(map[string]*source.NormalizedRepositoryActivity)

	add := func(repoFull string, fn func(*source.NormalizedRepositoryActivity)) {
		p, ok := byFull[repoFull]
		if !ok {
			return
		}
		ra := ensureRepo(m, p, repoFull)
		fn(ra)
	}

	for _, c := range out.Commits {
		add(c.RepoFullName, func(ra *source.NormalizedRepositoryActivity) { ra.CommitCount++ })
	}
	for _, pr := range out.PullRequests {
		add(pr.RepoFullName, func(ra *source.NormalizedRepositoryActivity) { ra.PullRequestCount++ })
	}
	for _, iss := range out.Issues {
		add(iss.RepoFullName, func(ra *source.NormalizedRepositoryActivity) { ra.IssueCount++ })
	}
	for _, r := range out.ExtraRaw {
		repo := strings.TrimSpace(r.Repo)
		if repo == "" {
			continue
		}
		switch r.Type {
		case domain.ActivityCommit:
			add(repo, func(ra *source.NormalizedRepositoryActivity) { ra.CommitCount++ })
		case domain.ActivityPR:
			add(repo, func(ra *source.NormalizedRepositoryActivity) { ra.PullRequestCount++ })
		case domain.ActivityIssue:
			add(repo, func(ra *source.NormalizedRepositoryActivity) { ra.IssueCount++ })
		default:
			add(repo, func(ra *source.NormalizedRepositoryActivity) { ra.CommitCount++ })
		}
	}

	out.Repositories = out.Repositories[:0]
	for _, r := range m {
		cc := r.CommitCount
		pc := r.PullRequestCount
		ic := r.IssueCount
		r.ActivityScore = cc*1 + pc*3 + ic*2
		if len(r.DetectedThemes) == 0 {
			r.DetectedThemes = inferThemesGitLab(cc, pc, ic)
		}
		if len(r.StrongestSignals) == 0 {
			r.StrongestSignals = strongestSignalsGitLab(cc, pc, ic)
		}
		out.Repositories = append(out.Repositories, *r)
	}
	sort.Slice(out.Repositories, func(i, j int) bool {
		if out.Repositories[i].ActivityScore != out.Repositories[j].ActivityScore {
			return out.Repositories[i].ActivityScore > out.Repositories[j].ActivityScore
		}
		return out.Repositories[i].FullName < out.Repositories[j].FullName
	})
}

func finalizeGitLabOwnedActivity(
	out *source.NormalizedActivityResult,
	projects []projectResp,
	user source.GitLabCurrentUser,
	aliases []string,
	allCommits []source.NormalizedCommit,
	allMRs []mrRepoRow,
	allIssues []issueRepoRow,
	extraCandidates []domain.RawActivity,
	fetchedEventsInRange int,
	excludedEventsNotMine int,
) error {
	identity := identityEmailSet(user)
	aliasSet := aliasEmailSet(aliases)

	diag := &source.GitLabOwnershipDiagnostics{
		FetchedRepos:          len(projects),
		FetchedCommits:        len(allCommits),
		FetchedMRs:            len(allMRs),
		FetchedIssues:         len(allIssues),
		ExcludedEventsNotMine: excludedEventsNotMine,
	}

	out.Commits = out.Commits[:0]
	for _, c := range allCommits {
		inc, notMine, unk := commitOwnershipOutcome(c, identity, aliasSet)
		if inc {
			out.Commits = append(out.Commits, c)
			continue
		}
		if unk {
			diag.ExcludedCommitsUnknownAuthor++
			continue
		}
		if notMine {
			diag.ExcludedCommitsNotMine++
		}
	}
	diag.IncludedCommits = len(out.Commits)

	out.PullRequests = out.PullRequests[:0]
	for _, row := range allMRs {
		if !mrOwned(row.mr, user.ID) {
			diag.ExcludedMRsNotMine++
			continue
		}
		diag.IncludedMRs++
		out.PullRequests = append(out.PullRequests, mapMR(row.repoFull, row.mr))
	}

	out.Issues = out.Issues[:0]
	for _, row := range allIssues {
		if !issueOwned(row.iss, user.ID) {
			diag.ExcludedIssuesNotMine++
			continue
		}
		diag.IncludedIssues++
		out.Issues = append(out.Issues, mapIssue(row.repoFull, row.iss))
	}

	out.ExtraRaw = dedupeGitLabExtras(out, extraCandidates)

	rebuildGitLabRepositories(out, projects)

	diag.IncludedRepos = len(out.Repositories)

	rawFetched := len(allCommits) + len(allMRs) + len(allIssues) + fetchedEventsInRange
	included := len(out.Commits) + len(out.PullRequests) + len(out.Issues) + len(out.ExtraRaw)

	out.GitLabOwnership = diag

	if included == 0 && rawFetched == 0 {
		out.Counts = source.ActivityCounts{}
		return ErrNoActivity
	}
	if included == 0 {
		out.Counts = source.ActivityCounts{}
		return ErrNoOwnedGitLabActivity
	}

	out.Counts = source.ActivityCounts{
		Commits:      len(out.Commits),
		PullRequests: len(out.PullRequests),
		Issues:       len(out.Issues),
		Repositories: diag.IncludedRepos,
	}
	return nil
}
