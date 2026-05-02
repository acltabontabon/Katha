package pipeline

import (
	"encoding/json"
	"fmt"
	"strings"

	"Katha/internal/domain"
)

type chapterLLMEnvelope struct {
	Chapter domain.ChapterNarrative `json:"chapter"`
}

func parseChapterLLMOutput(raw string, chapterNumber int) (domain.ChapterNarrative, error) {
	j, _, err := extractJSONFromModelOutput(strings.TrimSpace(raw))
	if err != nil {
		return domain.ChapterNarrative{}, err
	}
	var env chapterLLMEnvelope
	if err := json.Unmarshal([]byte(j), &env); err != nil {
		return domain.ChapterNarrative{}, err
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
	normalizeChapterCarryForwardInPlace(&ch)
	if ch.Title == "" || len(ch.Body) == 0 {
		return domain.ChapterNarrative{}, fmt.Errorf("missing title or body")
	}
	if ch.CarryForward == nil || strings.TrimSpace(ch.CarryForward.Summary) == "" {
		return domain.ChapterNarrative{}, fmt.Errorf("missing carryForward summary")
	}
	return ch, nil
}

func normalizeChapterCarryForwardInPlace(ch *domain.ChapterNarrative) {
	if ch == nil || ch.CarryForward == nil {
		return
	}
	cf := ch.CarryForward
	cf.Summary = normalizeCarryForwardIdentifiers(strings.TrimSpace(cf.Summary))
	cf.Takeaway = normalizeCarryForwardIdentifiers(strings.TrimSpace(cf.Takeaway))
	cf.NextThread = normalizeCarryForwardIdentifiers(strings.TrimSpace(cf.NextThread))
	var tps []string
	for _, s := range cf.TalkingPoints {
		s = normalizeCarryForwardIdentifiers(strings.TrimSpace(s))
		if s != "" {
			tps = append(tps, s)
		}
	}
	if len(tps) > 4 {
		tps = tps[:4]
	}
	cf.TalkingPoints = tps
	var ev []domain.ChapterEvidenceGroup
	for _, g := range cf.Evidence {
		label := normalizeCarryForwardIdentifiers(strings.TrimSpace(g.Label))
		var items []string
		for _, it := range g.Items {
			it = normalizeCarryForwardIdentifiers(strings.TrimSpace(it))
			if it != "" {
				items = append(items, it)
			}
		}
		if len(items) > 10 {
			items = items[:10]
		}
		if label != "" && len(items) > 0 {
			ev = append(ev, domain.ChapterEvidenceGroup{Label: label, Items: items})
		}
	}
	if len(ev) > 10 {
		ev = ev[:10]
	}
	cf.Evidence = ev
}

// SynthesizeThreadFromCarryForward fills material.thread for API/back-compat from carryForward.
func SynthesizeThreadFromCarryForward(cf *domain.ChapterCarryForward) domain.MaterialThread {
	if cf == nil {
		return domain.MaterialThread{}
	}
	label := "Worth carrying forward"
	for _, g := range cf.Evidence {
		if s := strings.TrimSpace(g.Label); s != "" {
			label = s
			break
		}
	}
	return domain.MaterialThread{
		Label:   label,
		Summary: strings.TrimSpace(cf.Summary),
	}
}
