package domain

import (
	"errors"
	"sort"
	"strings"
	"time"
)

// SortedMaterialSourceKeys returns unique lowercased fragment Source values, sorted for stable comparison.
func SortedMaterialSourceKeys(frags []MaterialFragment) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, f := range frags {
		k := strings.ToLower(strings.TrimSpace(f.Source))
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// MaterialSourcesFingerprint is a stable string fingerprint for sorted unique source keys (e.g. from SortedMaterialSourceKeys).
func MaterialSourcesFingerprint(sortedSources []string) string {
	return strings.Join(sortedSources, "|")
}

func parseChapterTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, errors.New("empty time")
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err == nil {
		return t.UTC(), nil
	}
	return time.Parse(time.RFC3339, s)
}

// SameChapterIdentity is true when preset, UTC range bounds, and material source fingerprint all match
// the recent row—i.e. regenerating the same chapter may reuse the same closing line.
func SameChapterIdentity(a TimeRange, aFrags []MaterialFragment, b RecentChapterDedup) bool {
	if b.RangePreset != a.Preset {
		return false
	}
	bFrom, err1 := parseChapterTime(b.RangeStart)
	bTo, err2 := parseChapterTime(b.RangeEnd)
	if err1 != nil || err2 != nil {
		return false
	}
	aFrom, aTo := a.From.UTC(), a.To.UTC()
	if !aFrom.Equal(bFrom) || !aTo.Equal(bTo) {
		return false
	}
	aKeys := SortedMaterialSourceKeys(aFrags)
	bKeys := append([]string(nil), b.MaterialSources...)
	sort.Strings(bKeys)
	return MaterialSourcesFingerprint(aKeys) == MaterialSourcesFingerprint(bKeys)
}
