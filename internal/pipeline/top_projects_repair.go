package pipeline

import (
	"strings"

	"Katha/internal/domain"
)

var syntheticTopProjectRepoLabels = []string{
	"other repositories",
	"other repos",
	"misc repositories",
	"additional repositories",
	"remaining repositories",
	"several repositories",
	"multiple repositories",
}

func isSyntheticTopProjectRepoLabel(repo string) bool {
	n := strings.ToLower(strings.TrimSpace(repo))
	for _, s := range syntheticTopProjectRepoLabels {
		if n == s {
			return true
		}
	}
	return false
}

func knownRepoIndex(known []string) map[string]string {
	out := make(map[string]string, len(known))
	for _, k := range known {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		out[strings.ToLower(k)] = k
	}
	return out
}

// mapRepoToKnown returns the evidence path when repo matches known after canonicalization.
func mapRepoToKnown(provider, repo string, byLower map[string]string) (matched string, ok bool) {
	c := canonicalizeRepoPath(provider, strings.TrimSpace(repo))
	if c == "" {
		return "", false
	}
	if full, ok2 := byLower[strings.ToLower(c)]; ok2 {
		return full, true
	}
	return "", false
}

func mergeStringSlicesDedupe(a, b []string) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	var out []string
	for _, src := range [][]string{a, b} {
		for _, s := range src {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			key := strings.ToLower(s)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}

// repairTopProjectsRollup removes synthetic rollup rows, maps repos to evidence paths, caps at five,
// and fills otherRepositoriesSummary from inventory overflow. Returns debug metadata for diagnostics.
func repairTopProjectsRollup(d *finalStoryDraft, provider string, known []string, inv []RepoInventoryEntry) *domain.Stage3ValidationDebug {
	if d == nil {
		return nil
	}
	dbg := &domain.Stage3ValidationDebug{
		AllowedRepositories: append([]string(nil), known...),
	}
	for _, tp := range d.TopProjects {
		if strings.TrimSpace(tp.Repo) != "" {
			dbg.TopProjectsReturned = append(dbg.TopProjectsReturned, strings.TrimSpace(tp.Repo))
		}
	}

	byLower := knownRepoIndex(known)
	var synthetic []string
	var cleaned []finalTopProject
	for _, tp := range d.TopProjects {
		r := strings.TrimSpace(tp.Repo)
		if r == "" {
			continue
		}
		if isSyntheticTopProjectRepoLabel(r) {
			synthetic = append(synthetic, r)
			dbg.MovedSyntheticRollupsToSummary = true
			continue
		}
		if full, ok := mapRepoToKnown(provider, r, byLower); ok {
			tp.Repo = full
			cleaned = append(cleaned, tp)
			continue
		}
		cleaned = append(cleaned, finalTopProject{
			Repo:            canonicalizeRepoPath(provider, r),
			Summary:         tp.Summary,
			WhyItMatters:    tp.WhyItMatters,
			EvidenceCommits: tp.EvidenceCommits,
			ActivityCount:   tp.ActivityCount,
			Themes:          tp.Themes,
		})
	}

	seenRepo := make(map[string]struct{})
	var uniq []finalTopProject
	for _, tp := range cleaned {
		r := strings.TrimSpace(tp.Repo)
		if r == "" {
			continue
		}
		key := strings.ToLower(r)
		if _, ok := seenRepo[key]; ok {
			continue
		}
		seenRepo[key] = struct{}{}
		uniq = append(uniq, tp)
	}

	invRepos := make([]string, 0, len(inv))
	for _, e := range inv {
		if strings.TrimSpace(e.RepoName) != "" {
			invRepos = append(invRepos, strings.TrimSpace(e.RepoName))
		}
	}
	tpByLower := make(map[string]finalTopProject, len(uniq))
	for _, tp := range uniq {
		tpByLower[strings.ToLower(strings.TrimSpace(tp.Repo))] = tp
	}
	var ordered []finalTopProject
	for _, name := range invRepos {
		if tp, ok := tpByLower[strings.ToLower(name)]; ok {
			ordered = append(ordered, tp)
			if len(ordered) >= 5 {
				break
			}
		}
	}
	if len(ordered) < 5 {
	outer:
		for _, tp := range uniq {
			k := strings.ToLower(strings.TrimSpace(tp.Repo))
			for _, o := range ordered {
				if strings.ToLower(strings.TrimSpace(o.Repo)) == k {
					continue outer
				}
			}
			ordered = append(ordered, tp)
			if len(ordered) >= 5 {
				break
			}
		}
	}
	if len(ordered) > 5 {
		ordered = ordered[:5]
	}
	d.TopProjects = ordered
	dbg.SyntheticRollupsDetected = append([]string(nil), synthetic...)

	topSet := make(map[string]struct{}, len(d.TopProjects))
	for _, tp := range d.TopProjects {
		topSet[strings.ToLower(strings.TrimSpace(tp.Repo))] = struct{}{}
	}
	var overflowInv []string
	for _, name := range invRepos {
		if _, inTop := topSet[strings.ToLower(name)]; !inTop {
			if _, known := byLower[strings.ToLower(name)]; known {
				overflowInv = append(overflowInv, name)
			}
		}
	}

	var modelRepos []string
	if d.OtherRepositoriesSummary != nil {
		for _, r := range d.OtherRepositoriesSummary.Repositories {
			r = strings.TrimSpace(r)
			if r == "" {
				continue
			}
			if full, ok := mapRepoToKnown(provider, r, byLower); ok {
				if _, inTop := topSet[strings.ToLower(full)]; !inTop {
					modelRepos = append(modelRepos, full)
				}
			}
		}
	}
	merged := mergeStringSlicesDedupe(overflowInv, modelRepos)
	if len(merged) == 0 {
		d.OtherRepositoriesSummary = nil
	} else {
		sum := ""
		if d.OtherRepositoriesSummary != nil {
			sum = strings.TrimSpace(d.OtherRepositoriesSummary.Summary)
		}
		if sum == "" {
			sum = "Smaller updates also appeared across additional repositories in this range."
		}
		d.OtherRepositoriesSummary = &domain.OtherRepositoriesSummary{
			Count:        len(merged),
			Repositories: append([]string(nil), merged...),
			Summary:      sum,
		}
	}

	dbg.TopProjectsCount = len(d.TopProjects)
	if d.OtherRepositoriesSummary != nil {
		dbg.OtherRepositoriesSummaryCount = d.OtherRepositoriesSummary.Count
	}
	return dbg
}
