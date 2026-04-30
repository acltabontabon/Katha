package pipeline

import (
	"encoding/json"
	"fmt"
	"strings"

	"Katha/internal/domain"
)

func buildGenerationDebugSummary(evidence []repoEvidence, interp []repoInterpretation, stage3 domain.GenerationStageDiagnostics) string {
	var lines []string
	lines = append(lines, fmt.Sprintf("stage3_promptChars=%d retried=%v retryCount=%d final=%s",
		stage3.PromptChars, stage3.Retried, stage3.RetryCount, stage3.FinalResult))
	for _, e := range evidence {
		top := strings.Join(e.CommitMessages, " | ")
		if len(top) > 240 {
			top = top[:240] + "…"
		}
		lines = append(lines, fmt.Sprintf("repo=%s commits_sent=%d omitted=%d top=%q", e.Repo, e.CommitsIncluded, e.CommitsOmitted, top))
	}
	if len(interp) > 0 {
		b, _ := json.Marshal(interp)
		s := string(b)
		if len(s) > 600 {
			s = s[:600] + "…"
		}
		lines = append(lines, "interpretations_sample="+s)
	}
	return strings.Join(lines, "\n")
}
