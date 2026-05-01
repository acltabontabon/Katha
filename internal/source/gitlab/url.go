package gitlab

import (
	"net/url"
	"strings"
)

const apiSuffix = "/api/v4"

// NormalizeBaseURL trims trailing slashes and validates scheme/host.
func NormalizeBaseURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimRight(s, "/")
	if s == "" {
		return "", errBadHost
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", errBadHost
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", errBadHost
	}
	// Reconstruct without path/query for base (GitLab base is origin only).
	base := u.Scheme + "://" + u.Host
	return base, nil
}

// APIBase returns {base}/api/v4 without trailing slash.
func APIBase(base string) string {
	b := strings.TrimRight(strings.TrimSpace(base), "/")
	return b + apiSuffix
}

// EncodeProjectPath encodes "group/sub/project" for path segments in GitLab API URLs.
func EncodeProjectPath(path string) string {
	path = strings.Trim(path, "/")
	return url.PathEscape(path)
}

// DisplayHost returns a host-like string for UI (for example "gitlab.com" or "gitlab.example.com")
// without scheme or trailing slash. Empty input defaults to "gitlab.com".
func DisplayHost(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "gitlab.com"
	}
	raw = strings.TrimRight(raw, "/")
	raw = strings.TrimPrefix(raw, "https://")
	raw = strings.TrimPrefix(raw, "http://")
	return raw
}
