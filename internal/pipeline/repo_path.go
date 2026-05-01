package pipeline

import "strings"

// canonicalizeRepoPath normalizes a repository path from model output for comparison and storage.
// provider is optional (e.g. "github", "gitlab"); GitHub owner/repo is lowercased for stable matching.
func canonicalizeRepoPath(provider, repoPath string) string {
	s := strings.TrimSpace(repoPath)
	s = strings.TrimRight(s, "/")
	if s == "" {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "github":
		return strings.ToLower(s)
	default:
		return s
	}
}
