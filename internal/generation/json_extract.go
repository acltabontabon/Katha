package generation

import "strings"

// StripMarkdownCodeFences removes a leading ```json / ``` fence and matching closing fence when present.
func StripMarkdownCodeFences(s string) string {
	s = strings.TrimSpace(s)
	const maxPasses = 4
	for pass := 0; pass < maxPasses; pass++ {
		low := strings.ToLower(s)
		if !strings.HasPrefix(low, "```") {
			break
		}
		// Drop opening fence line (``` or ```json)
		rest := s
		if nl := strings.Index(rest, "\n"); nl >= 0 {
			rest = rest[nl+1:]
		} else {
			// No newline: strip up to 8 chars of fence
			rest = strings.TrimPrefix(rest, "`")
			rest = strings.TrimPrefix(rest, "`")
			rest = strings.TrimPrefix(rest, "`")
			if strings.HasPrefix(strings.ToLower(rest), "json") {
				rest = rest[4:]
			}
			rest = strings.TrimSpace(rest)
		}
		rest = strings.TrimSpace(rest)
		if idx := strings.LastIndex(rest, "```"); idx >= 0 {
			rest = strings.TrimSpace(rest[:idx]) + strings.TrimSpace(rest[idx+3:])
		}
		s = strings.TrimSpace(rest)
	}
	return strings.TrimSpace(s)
}

// extractJSON returns the first balanced JSON object or array from raw model output (sanitized).
func extractJSON(rawText string) (string, error) {
	return ExtractJSON(SanitizeModelOutput(rawText))
}
