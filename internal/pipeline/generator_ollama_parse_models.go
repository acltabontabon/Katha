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

func parseChapterLLMOutput(raw string, chapterNumber int, writingMode string) (domain.ChapterNarrative, error) {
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
	inferCarryForwardV2Version(ch.CarryForward, writingMode)
	if ch.CarryForward == nil || !ch.CarryForward.IsCarryForwardV2() {
		return domain.ChapterNarrative{}, fmt.Errorf("carryForward must be version 2 work memory")
	}
	if err := quickValidateCarryForwardShape(ch.CarryForward, writingMode); err != nil {
		return domain.ChapterNarrative{}, err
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
	case "monthly_arc", "year_to_date":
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

func quickValidateCarryForwardShape(cf *domain.ChapterCarryForward, writingMode string) error {
	if cf == nil || !cf.IsCarryForwardV2() {
		return fmt.Errorf("carryForward shape")
	}
	switch writingMode {
	case "field_note":
		if strings.TrimSpace(cf.Takeaway) == "" || len(cf.KeepGoingWith) < 2 {
			return fmt.Errorf("carryForward field_note requires takeaway and keepGoingWith (2+)")
		}
	case "monthly_arc", "year_to_date":
		if strings.TrimSpace(cf.OneSentence) == "" || len(cf.WhatMovedForwardLines) < 3 ||
			strings.TrimSpace(cf.WhatThisSays) == "" || strings.TrimSpace(cf.WhatToContinue) == "" {
			return fmt.Errorf("carryForward arc requires oneSentence, 3+ lines, whatThisSays, whatToContinue")
		}
	default:
		if strings.TrimSpace(cf.WhatMovedForward) == "" || strings.TrimSpace(cf.WhyItMattered) == "" ||
			strings.TrimSpace(cf.WhatToContinue) == "" {
			return fmt.Errorf("carryForward chapter mode requires whatMovedForward, whyItMattered, whatToContinue")
		}
	}
	return nil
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
	cf.Takeaway = normalizeCarryForwardIdentifiers(strings.TrimSpace(cf.Takeaway))
	cf.WhatMovedForward = normalizeCarryForwardIdentifiers(strings.TrimSpace(cf.WhatMovedForward))
	cf.WhyItMattered = normalizeCarryForwardIdentifiers(strings.TrimSpace(cf.WhyItMattered))
	cf.WhatToContinue = normalizeCarryForwardIdentifiers(strings.TrimSpace(cf.WhatToContinue))
	cf.OneSentence = normalizeCarryForwardIdentifiers(strings.TrimSpace(cf.OneSentence))
	cf.WhatThisSays = normalizeCarryForwardIdentifiers(strings.TrimSpace(cf.WhatThisSays))
	var kg []string
	for _, s := range cf.KeepGoingWith {
		s = normalizeCarryForwardIdentifiers(strings.TrimSpace(s))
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
		s = normalizeCarryForwardIdentifiers(strings.TrimSpace(s))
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
