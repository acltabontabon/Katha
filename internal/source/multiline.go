package source

import "strings"

// NonEmptyLines splits block by newline and returns trimmed non-empty lines in order.
func NonEmptyLines(block string) []string {
	var out []string
	for _, line := range strings.Split(block, "\n") {
		if s := strings.TrimSpace(line); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// CommaSeparatedTokensAcrossLines splits each non-empty line by comma and collects trimmed non-empty tokens in order.
func CommaSeparatedTokensAcrossLines(block string) []string {
	var out []string
	for _, line := range NonEmptyLines(block) {
		for _, part := range strings.Split(line, ",") {
			if p := strings.TrimSpace(part); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}
