package generation

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/generation/modeljson"
)

type chapterLLMEnvelope struct {
	Chapter domain.ChapterNarrative `json:"chapter"`
}

func parseChapterLLMOutput(raw string, chapterNumber int, writingMode string) (domain.ChapterNarrative, error) {
	j, _, err := modeljson.ExtractJSONFromModelOutput(strings.TrimSpace(raw))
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
	inferCarryForwardV2Version(ch.CarryForward, writingMode)
	// Soft-handle carryForward shape: ensure a v2 stub exists so the per-field repair pass can
	// rewrite a missing or wrong-mode carryForward honestly. Shape correctness is the validator's job;
	// rejecting here would skip the repair stage and surface a misleading json_parse_failed.
	if ch.CarryForward == nil {
		ch.CarryForward = &domain.ChapterCarryForward{Version: domain.CarryForwardVersionV2}
	} else {
		ch.CarryForward.Version = domain.CarryForwardVersionV2
	}
	if ch.Title == "" || len(ch.Body) == 0 {
		return domain.ChapterNarrative{}, fmt.Errorf("missing title or body")
	}
	return ch, nil
}

func inferCarryForwardV2Version(cf *domain.ChapterCarryForward, writingMode string) {
	if cf == nil {
		return
	}
	if cf.Version == domain.CarryForwardVersionV2 {
		return
	}
	switch writingMode {
	case "field_note":
		if strings.TrimSpace(cf.Takeaway) != "" && len(cf.KeepGoingWith) >= 2 {
			cf.Version = domain.CarryForwardVersionV2
		}
	case "year_to_date":
		if strings.TrimSpace(cf.OneSentence) != "" && len(cf.WhatMovedForwardLines) >= 2 &&
			strings.TrimSpace(cf.WhatThisSays) != "" && strings.TrimSpace(cf.WhatToContinue) != "" {
			cf.Version = domain.CarryForwardVersionV2
		}
	case "monthly_arc":
		if strings.TrimSpace(cf.OneSentence) != "" && len(cf.WhatMovedForwardLines) >= 3 &&
			strings.TrimSpace(cf.WhatThisSays) != "" && strings.TrimSpace(cf.WhatToContinue) != "" {
			cf.Version = domain.CarryForwardVersionV2
		}
	default:
		if strings.TrimSpace(cf.WhatMovedForward) != "" && strings.TrimSpace(cf.WhyItMattered) != "" &&
			strings.TrimSpace(cf.WhatToContinue) != "" {
			cf.Version = domain.CarryForwardVersionV2
		}
	}
}

func normalizeChapterCarryForwardInPlace(ch *domain.ChapterNarrative) {
	if ch == nil || ch.CarryForward == nil {
		return
	}
	cf := ch.CarryForward
	if cf.Version == domain.CarryForwardVersionV2 {
		cf.Summary = ""
		cf.TalkingPoints = nil
		cf.Evidence = nil
		cf.NextThread = ""
	}
	cf.Takeaway = NormalizeCarryForwardIdentifiers(strings.TrimSpace(cf.Takeaway))
	cf.WhatMovedForward = NormalizeCarryForwardIdentifiers(strings.TrimSpace(cf.WhatMovedForward))
	cf.WhyItMattered = NormalizeCarryForwardIdentifiers(strings.TrimSpace(cf.WhyItMattered))
	cf.WhatToContinue = NormalizeCarryForwardIdentifiers(strings.TrimSpace(cf.WhatToContinue))
	cf.OneSentence = NormalizeCarryForwardIdentifiers(strings.TrimSpace(cf.OneSentence))
	cf.WhatThisSays = NormalizeCarryForwardIdentifiers(strings.TrimSpace(cf.WhatThisSays))
	var kg []string
	for _, s := range cf.KeepGoingWith {
		s = NormalizeCarryForwardIdentifiers(strings.TrimSpace(s))
		if s != "" {
			kg = append(kg, s)
		}
	}
	if len(kg) > 4 {
		kg = kg[:4]
	}
	cf.KeepGoingWith = kg
	var lines []string
	for _, s := range cf.WhatMovedForwardLines {
		s = NormalizeCarryForwardIdentifiers(strings.TrimSpace(s))
		if s != "" {
			lines = append(lines, s)
		}
	}
	if len(lines) > 5 {
		lines = lines[:5]
	}
	cf.WhatMovedForwardLines = lines
}

// SynthesizeThreadFromCarryForward fills material.thread for API/back-compat from carryForward v2.
func SynthesizeThreadFromCarryForward(cf *domain.ChapterCarryForward) domain.MaterialThread {
	if cf == nil || !cf.IsCarryForwardV2() {
		return domain.MaterialThread{}
	}
	label := "What moved"
	switch {
	case strings.TrimSpace(cf.OneSentence) != "":
		return domain.MaterialThread{Label: label, Summary: strings.TrimSpace(cf.OneSentence)}
	case strings.TrimSpace(cf.WhatMovedForward) != "":
		return domain.MaterialThread{Label: label, Summary: strings.TrimSpace(cf.WhatMovedForward)}
	case strings.TrimSpace(cf.Takeaway) != "":
		return domain.MaterialThread{Label: label, Summary: strings.TrimSpace(cf.Takeaway)}
	default:
		if len(cf.WhatMovedForwardLines) > 0 {
			return domain.MaterialThread{Label: label, Summary: strings.TrimSpace(cf.WhatMovedForwardLines[0])}
		}
	}
	return domain.MaterialThread{}
}
