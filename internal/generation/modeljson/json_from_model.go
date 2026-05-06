package modeljson

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/acltabontabon/katha/internal/domain"
)

var ThinkingTraceRE = regexp.MustCompile(
	`(?is)\x3cthink\x3e.*?\x3c/think\x3e|` +
		`\x3cthinking\x3e.*?\x3c/thinking\x3e|` +
		`\x3credacted\x5fthinking\x3e.*?\x3c/redacted\x5fthinking\x3e`,
)

const OllamaLogPreviewRunes = 1000

// JSONExtractionDiagnostics captures signals from model output before JSON parse.
type JSONExtractionDiagnostics struct {
	DetectedThinkingBlock bool
	DetectedMarkdownFence bool
	DetectedJSONCandidate bool
	ExtractedJSONPreview  string
}

func StripThinkingTraces(s string) string {
	s = strings.TrimSpace(s)
	s = ThinkingTraceRE.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	low := strings.ToLower(s)
	for _, key := range []string{"```thinking", "```reasoning"} {
		idx := strings.Index(low, key)
		if idx < 0 {
			continue
		}
		rest := s[idx+len(key):]
		closeIdx := strings.Index(rest, "```")
		if closeIdx < 0 {
			continue
		}
		s = strings.TrimSpace(rest[closeIdx+3:])
		low = strings.ToLower(s)
	}
	return strings.TrimSpace(s)
}

func PreviewRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || s == "" {
		return ""
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= maxRunes {
			b.WriteString("…")
			break
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}

func ModelTextHasRedactedThinking(s string) bool {
	return strings.Contains(strings.ToLower(s), "<think>")
}

func ModelTextHasMarkdownFence(s string) bool {
	return strings.Contains(s, "```")
}

func ModelTextStartsWithJSONDelim(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(t)
	return r == '{' || r == '['
}

// extractBalancedJSONValue returns the substring from s[start] through the matching
// closing bracket/brace for a JSON object or array, respecting strings and escapes.
func extractBalancedJSONValue(s string, start int) (end int, err error) {
	if start < 0 || start >= len(s) {
		return -1, errors.New("invalid start index for JSON scan")
	}
	open := s[start]
	if open != '{' && open != '[' {
		return -1, errors.New("expected '{' or '[' at start of JSON value")
	}
	var stack []byte
	switch open {
	case '{':
		stack = append(stack, '}')
	case '[':
		stack = append(stack, ']')
	}
	inStr := false
	esc := false
	for i := start + 1; i < len(s); i++ {
		c := s[i]
		if inStr {
			if esc {
				esc = false
				continue
			}
			if c == '\\' {
				esc = true
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			stack = append(stack, '}')
		case '[':
			stack = append(stack, ']')
		case '}', ']':
			if len(stack) == 0 {
				return -1, errors.New("unbalanced JSON delimiters")
			}
			want := stack[len(stack)-1]
			if c != want {
				return -1, fmt.Errorf("unexpected closing %q, want %q", c, want)
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return i, nil
			}
		}
	}
	return -1, errors.New("unclosed JSON object or array")
}

// ExtractJSONFromModelOutput strips thinking blocks and markdown fences, then returns
// the first balanced JSON object or array substring.
func ExtractJSONFromModelOutput(raw string) (json string, diag JSONExtractionDiagnostics, err error) {
	rawTrim := strings.TrimSpace(raw)
	diag.DetectedThinkingBlock = ThinkingTraceRE.MatchString(rawTrim)
	diag.DetectedMarkdownFence = ModelTextHasMarkdownFence(rawTrim)
	sanitized := SanitizeModelOutput(raw)
	out, err := ExtractJSON(sanitized)
	if err != nil {
		return "", diag, err
	}
	diag.DetectedJSONCandidate = true
	diag.ExtractedJSONPreview = PreviewRunes(out, OllamaLogPreviewRunes)
	return out, diag, nil
}

// ExtractJSONCandidateAllowIncomplete returns the substring from the first '{' or '[' to
// end-of-text after sanitizing thinking blocks and markdown fences, even when the JSON is
// not fully balanced. The returned `complete` flag is true only when balanced extraction
// would have succeeded. Used for feeding malformed model output to the JSON repair stage.
func ExtractJSONCandidateAllowIncomplete(raw string) (candidate string, complete bool) {
	sanitized := SanitizeModelOutput(raw)
	if balanced, err := ExtractJSON(sanitized); err == nil {
		return balanced, true
	}
	s := strings.TrimSpace(sanitized)
	firstObj := strings.IndexByte(s, '{')
	firstArr := strings.IndexByte(s, '[')
	start := -1
	switch {
	case firstObj >= 0 && (firstArr < 0 || firstObj <= firstArr):
		start = firstObj
	case firstArr >= 0:
		start = firstArr
	}
	if start < 0 {
		return "", false
	}
	return strings.TrimSpace(s[start:]), false
}

// IsStructuralJSONError reports whether the given error looks like a JSON structure failure
// (unclosed brace/array, unexpected EOF, unterminated string) suitable for one repair attempt.
func IsStructuralJSONError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, sub := range []string{
		"unclosed json object or array",
		"unexpected end of json input",
		"unterminated string",
		"unexpected eof",
		"unbalanced json delimiters",
		"unexpected closing",
	} {
		if strings.Contains(msg, sub) {
			return true
		}
	}
	return false
}

func yesNoString(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// ApplyJSONExtractionToStageDiagnostics copies extraction signals into stage diagnostics for the UI.
func ApplyJSONExtractionToStageDiagnostics(diag *domain.GenerationStageDiagnostics, rawModel string, ext JSONExtractionDiagnostics, extractedJSON string) {
	if diag == nil {
		return
	}
	diag.RawModelOutputPreview = PreviewRunes(rawModel, OllamaLogPreviewRunes)
	if strings.TrimSpace(extractedJSON) != "" {
		diag.ExtractedJSONPreview = PreviewRunes(extractedJSON, OllamaLogPreviewRunes)
	} else if ext.ExtractedJSONPreview != "" {
		diag.ExtractedJSONPreview = ext.ExtractedJSONPreview
	}
	diag.DetectedThinkingBlock = yesNoString(ext.DetectedThinkingBlock)
	diag.DetectedMarkdownFence = yesNoString(ext.DetectedMarkdownFence)
	diag.DetectedJSONCandidate = yesNoString(ext.DetectedJSONCandidate || strings.TrimSpace(extractedJSON) != "")
}
