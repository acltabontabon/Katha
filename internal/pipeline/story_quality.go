package pipeline

import (
	"strings"
	"unicode"
)

var bannedPhrases = []string{
	"growth and progress",
	"journey of growth",
	"journey of learning",
	"final stretch",
	"diverse contributors",
	"steady execution",
	"adaptive problem solving",
	"dominant thread",
	"code fragments",
	"event-level shifts",
	"intersection of build and design",
	"i am reminded",
	" as a journey",
	"reflect on the past",
	"looking back on this period",
}

var genericTitlePatterns = []string{
	"growth and progress",
	"steady progress",
	"a time of growth",
	"chapter of reflection",
	"looking back",
	"journey forward",
	"building momentum",
}

func validateStoryQuality(draft finalStoryDraft, activityTotal int) []string {
	var reasons []string
	opening := strings.TrimSpace(draft.Opening)
	if countOpeningUnits(opening) < 2 {
		reasons = append(reasons, "opening must be at least 2 sentences with concrete work")
	}
	title := strings.ToLower(strings.TrimSpace(draft.Title))
	if title == "" || isGenericTitle(title) {
		reasons = append(reasons, "title is missing or too generic")
	}
	corpus := joinDraftText(draft)
	low := strings.ToLower(corpus)
	for _, phrase := range bannedPhrases {
		if strings.Contains(low, phrase) {
			reasons = append(reasons, "contains banned phrase: "+phrase)
			break
		}
	}
	if sectionTooThin(draft.KeyMoments, activityTotal) {
		reasons = append(reasons, "keyMoments are too thin or too few for the amount of activity")
	}
	if sectionTooThin(draft.ProblemsSolved, activityTotal) {
		reasons = append(reasons, "problemsSolved are too thin or too few")
	}
	if sectionTooThin(draft.Learnings, activityTotal) {
		reasons = append(reasons, "learnings are too thin or too few")
	}
	if oneLinerMajority(draft.KeyMoments) || oneLinerMajority(draft.ProblemsSolved) {
		reasons = append(reasons, "too many one-line bullets in key sections")
	}
	return reasons
}

// countOpeningUnits counts readable “units” in an opening: sentence-ending punctuation,
// paragraph/line breaks, or semicolon-separated clauses. Models often omit final periods.
func countOpeningUnits(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	a := countSentences(s)
	b := countBreakDelimitedClauses(s)
	if a > b {
		return a
	}
	return b
}

func countBreakDelimitedClauses(s string) int {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	var parts []string
	if strings.Contains(s, "\n\n") {
		for _, p := range strings.Split(s, "\n\n") {
			if t := strings.TrimSpace(p); t != "" {
				parts = append(parts, t)
			}
		}
	} else {
		lines := strings.Split(s, "\n")
		nonEmpty := make([]string, 0, len(lines))
		for _, ln := range lines {
			if t := strings.TrimSpace(ln); t != "" {
				nonEmpty = append(nonEmpty, t)
			}
		}
		if len(nonEmpty) >= 2 {
			parts = nonEmpty
		} else if strings.Contains(s, ";") {
			for _, p := range strings.Split(s, ";") {
				if t := strings.TrimSpace(p); t != "" {
					parts = append(parts, t)
				}
			}
		}
	}
	if len(parts) < 2 {
		return 0
	}
	n := 0
	for _, p := range parts {
		if len(p) >= 15 && hasLetter(p) {
			n++
		}
	}
	return n
}

func countSentences(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	n := 0
	buf := strings.Builder{}
	for _, r := range s {
		buf.WriteRune(r)
		if r == '.' || r == '?' || r == '!' {
			frag := strings.TrimSpace(buf.String())
			buf.Reset()
			if len(frag) >= 12 && hasLetter(frag) {
				n++
			}
		}
	}
	tail := strings.TrimSpace(buf.String())
	if len(tail) >= 12 && hasLetter(tail) {
		n++
	}
	return n
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func isGenericTitle(title string) bool {
	for _, p := range genericTitlePatterns {
		if strings.Contains(title, p) {
			return true
		}
	}
	if len(strings.Fields(title)) <= 3 && (strings.Contains(title, "progress") || strings.Contains(title, "growth") || strings.Contains(title, "journey")) {
		return true
	}
	return false
}

func openingHasConcreteWorkSignals(s string) bool {
	low := strings.ToLower(s)
	if strings.Contains(low, "feat:") || strings.Contains(low, "fix:") || strings.Contains(low, "refactor:") ||
		strings.Contains(low, "docs:") || strings.Contains(low, "test:") || strings.Contains(low, "chore:") {
		return true
	}
	if strings.Contains(low, "pull request") || strings.Contains(low, "github.com") {
		return true
	}
	for i := 1; i < len(s)-1; i++ {
		if s[i] != '/' {
			continue
		}
		if unicode.IsLetter(rune(s[i-1])) && unicode.IsLetter(rune(s[i+1])) {
			return true
		}
	}
	return false
}

func joinDraftText(d finalStoryDraft) string {
	var b strings.Builder
	write := func(s string) {
		if strings.TrimSpace(s) != "" {
			b.WriteString(s)
			b.WriteByte(' ')
		}
	}
	write(d.Title)
	write(d.Summary)
	write(d.Opening)
	write(d.Narrative)
	for _, s := range d.Workstreams {
		write(s)
	}
	for _, p := range d.TopProjects {
		write(p.Summary)
		write(p.WhatHappened)
		write(p.WhyItMattered)
		for _, t := range p.Themes {
			write(t)
		}
	}
	for _, s := range d.KeyMoments {
		write(s)
	}
	for _, s := range d.ProblemsSolved {
		write(s)
	}
	for _, s := range d.FrictionPoints {
		write(s)
	}
	for _, s := range d.Learnings {
		write(s)
	}
	for _, s := range d.PerformanceReviewNotes {
		write(s)
	}
	for _, s := range d.NextChapter {
		write(s)
	}
	return b.String()
}

func sectionTooThin(items []string, activityTotal int) bool {
	if len(items) == 0 {
		return activityTotal >= 8
	}
	if activityTotal < 8 {
		return false
	}
	if len(items) < 2 {
		return true
	}
	return false
}

func oneLinerMajority(items []string) bool {
	if len(items) < 2 {
		return false
	}
	short := 0
	for _, s := range items {
		if len(strings.TrimSpace(s)) < 45 {
			short++
		}
	}
	return short*2 > len(items)
}
