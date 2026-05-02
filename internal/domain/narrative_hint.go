package domain

import (
	"strings"
	"unicode/utf8"
)

const narrativeHintExcerptRunes = 220

// NarrativeExcerptHint builds one compact line for writer deduplication (title, thread label, excerpt).
func NarrativeExcerptHint(title, threadLabel, openingLine string, body []string) string {
	title = strings.TrimSpace(title)
	threadLabel = strings.TrimSpace(threadLabel)
	openingLine = strings.TrimSpace(openingLine)
	var b strings.Builder
	b.WriteString(title)
	if threadLabel != "" {
		if b.Len() > 0 {
			b.WriteString(" | ")
		}
		b.WriteString(threadLabel)
	}
	excerpt := openingLine
	if len(body) > 0 {
		if excerpt != "" {
			excerpt += " "
		}
		excerpt += strings.TrimSpace(body[0])
	}
	excerpt = strings.Join(strings.Fields(excerpt), " ")
	excerpt = TruncateRunes(excerpt, narrativeHintExcerptRunes)
	if excerpt != "" {
		if b.Len() > 0 {
			b.WriteString(" — ")
		}
		b.WriteString(excerpt)
	}
	return strings.TrimSpace(b.String())
}

// TruncateRunes shortens s to at most max runes, appending an ellipsis if trimmed.
func TruncateRunes(s string, max int) string {
	if max <= 0 || s == "" {
		return ""
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= max-1 {
			b.WriteRune('…')
			break
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}
