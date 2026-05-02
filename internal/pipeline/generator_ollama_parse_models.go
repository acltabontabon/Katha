package pipeline

import (
	"encoding/json"
	"fmt"
	"strings"

	"Katha/internal/domain"
)

type chapterLLMEnvelope struct {
	Chapter  domain.ChapterNarrative `json:"chapter"`
	Material struct {
		Thread domain.MaterialThread `json:"thread"`
	} `json:"material"`
}

func parseChapterLLMOutput(raw string, chapterNumber int) (domain.ChapterNarrative, domain.MaterialThread, error) {
	j, _, err := extractJSONFromModelOutput(strings.TrimSpace(raw))
	if err != nil {
		return domain.ChapterNarrative{}, domain.MaterialThread{}, err
	}
	var env chapterLLMEnvelope
	if err := json.Unmarshal([]byte(j), &env); err != nil {
		return domain.ChapterNarrative{}, domain.MaterialThread{}, err
	}
	ch := env.Chapter
	ch.Number = chapterNumber
	ch.Title = strings.TrimSpace(ch.Title)
	ch.OpeningLine = strings.TrimSpace(ch.OpeningLine)
	if ch.ClosingLine != nil {
		s := strings.TrimSpace(*ch.ClosingLine)
		if s == "" {
			ch.ClosingLine = nil
		} else {
			ch.ClosingLine = &s
		}
	}
	var body []string
	for _, p := range ch.Body {
		p = strings.TrimSpace(p)
		if p != "" {
			body = append(body, p)
		}
	}
	ch.Body = body
	var tags []string
	for _, t := range ch.Tags {
		t = strings.TrimSpace(strings.ToLower(t))
		if t != "" {
			tags = append(tags, t)
		}
	}
	ch.Tags = tags
	th := env.Material.Thread
	th.Label = strings.TrimSpace(th.Label)
	th.Summary = strings.TrimSpace(th.Summary)
	if ch.Title == "" || len(ch.Body) == 0 {
		return domain.ChapterNarrative{}, domain.MaterialThread{}, fmt.Errorf("missing title or body")
	}
	return ch, th, nil
}
