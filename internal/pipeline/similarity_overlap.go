package pipeline

import (
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

// Range overlap fraction is intersection duration divided by the shorter of the two range durations.
const similarityRangeOverlapRelaxMin = 0.5

// When max Jaccard of material fragment sources vs any recent chapter meets this, treat material as highly overlapping.
const similarityMaterialJaccardRelaxMin = 0.55

// SimilarityRelaxContext gates whether cross-chapter title/closing/thread similarity issues downgrade to warnings.
type SimilarityRelaxContext struct {
	RelaxRecentSimilarity bool
	RangeOverlapMax       float64
	MaterialOverlapMax    float64
}

// ComputeSimilarityRelaxContext compares the chapter being generated to recent saved chapters.
func ComputeSimilarityRelaxContext(current domain.TimeRange, currentFrags []domain.MaterialFragment, recent []domain.RecentChapterDedup) SimilarityRelaxContext {
	var ctx SimilarityRelaxContext
	if len(recent) == 0 {
		return ctx
	}
	curFrom := current.From.UTC()
	curTo := current.To.UTC()
	if !curTo.After(curFrom) {
		return ctx
	}
	curDur := curTo.Sub(curFrom)
	curSources := materialSourceSet(currentFrags)

	for _, ch := range recent {
		if ro := rangeOverlapFraction(curFrom, curTo, curDur, ch.RangeStart, ch.RangeEnd); ro > ctx.RangeOverlapMax {
			ctx.RangeOverlapMax = ro
		}
		if mj := materialSourceJaccard(curSources, ch.MaterialSources); mj > ctx.MaterialOverlapMax {
			ctx.MaterialOverlapMax = mj
		}
	}
	ctx.RelaxRecentSimilarity = ctx.RangeOverlapMax >= similarityRangeOverlapRelaxMin ||
		ctx.MaterialOverlapMax >= similarityMaterialJaccardRelaxMin
	return ctx
}

func materialSourceSet(frags []domain.MaterialFragment) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, f := range frags {
		s := strings.ToLower(strings.TrimSpace(f.Source))
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func parseChapterRangeBound(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UTC(), true
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

// rangeOverlapFraction returns intersection duration divided by min(curDur, oldDur), or 0 if no overlap.
func rangeOverlapFraction(curFrom, curTo time.Time, curDur time.Duration, oldStartISO, oldEndISO string) float64 {
	oldFrom, ok1 := parseChapterRangeBound(oldStartISO)
	oldTo, ok2 := parseChapterRangeBound(oldEndISO)
	if !ok1 || !ok2 || !oldTo.After(oldFrom) {
		return 0
	}
	oldDur := oldTo.Sub(oldFrom)
	start := curFrom
	if oldFrom.After(start) {
		start = oldFrom
	}
	end := curTo
	if oldTo.Before(end) {
		end = oldTo
	}
	if !end.After(start) {
		return 0
	}
	inter := end.Sub(start)
	shorter := curDur
	if oldDur < shorter {
		shorter = oldDur
	}
	if shorter <= 0 {
		return 0
	}
	return float64(inter) / float64(shorter)
}

func materialSourceJaccard(a, b []string) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	set := map[string]struct{}{}
	for _, s := range a {
		set[s] = struct{}{}
	}
	inter := 0
	for _, s := range b {
		if _, ok := set[s]; ok {
			inter++
		}
	}
	union := len(a)
	for _, s := range b {
		if _, ok := set[s]; !ok {
			union++
		}
	}
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}
