package quality

import (
	"strings"
	"unicode"

	"github.com/acltabontabon/katha/internal/domain"
)

// DeriveDeterministicChapterTitle builds a safe journal-like title from material and mode when AI repair fails validation.
// Output always includes movement language (never a bare repo list).
func DeriveDeterministicChapterTitle(ch domain.ChapterNarrative, mat domain.ChapterMaterial, writingMode string) string {
	theme := pickDeterministicThemePhrase(mat, ch)
	switch writingMode {
	case "field_note":
		return "Making " + theme + " a Little Clearer"
	case "monthly_arc":
		return "A Month of Making " + theme + " Connect"
	case "year_to_date":
		return "Making " + theme + " Easier to Trust"
	default: // chapter (weekly / multi-day)
		return "When " + theme + " Started to Hold"
	}
}

func pickDeterministicThemePhrase(mat domain.ChapterMaterial, ch domain.ChapterNarrative) string {
	for _, f := range mat.Fragments {
		for _, d := range f.Details {
			if p := sanitizeThemeFromDetail(d); p != "" {
				return p
			}
		}
		if p := sanitizeThemeFromDetail(f.Label); p != "" {
			return p
		}
	}
	open := strings.TrimSpace(ch.OpeningLine)
	if p := firstNounPhraseFromSentence(open, 4); p != "" {
		return p
	}
	if ch.CarryForward != nil {
		if p := firstNounPhraseFromSentence(strings.TrimSpace(ch.CarryForward.WhatMovedForward), 4); p != "" {
			return p
		}
		if p := firstNounPhraseFromSentence(strings.TrimSpace(ch.CarryForward.OneSentence), 4); p != "" {
			return p
		}
	}
	return "Useful Work"
}

func sanitizeThemeFromDetail(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return firstNounPhraseFromSentence(s, 4)
}

func firstNounPhraseFromSentence(s string, maxWords int) string {
	s = strings.Trim(s, `"'“”`)
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	if len(words) > maxWords {
		words = words[:maxWords]
	}
	var out []string
	for _, w := range words {
		w = strings.TrimFunc(w, func(r rune) bool {
			return unicode.IsPunct(r) && r != '-'
		})
		if w == "" {
			continue
		}
		runes := []rune(strings.ToLower(w))
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
		}
		out = append(out, string(runes))
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, " ")
}
