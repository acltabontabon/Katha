package generation

import (
	"strings"
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
)

// TestParseChapterLLMOutput_YTDChapterShapeCFDoesNotHardFail asserts that when qwen returns a syntactically
// valid chapter envelope whose carryForward is shaped for chapter mode (whatMovedForward / whyItMattered /
// whatToContinue) while the request is year_to_date, parseChapterLLMOutput soft-handles the wrong shape,
// returns a v2 stub, and lets the per-field repair pass run downstream. It must not surface the legacy
// "carryForward arc requires ..." parse error which previously short-circuited the pipeline.
func TestParseChapterLLMOutput_YTDChapterShapeCFDoesNotHardFail(t *testing.T) {
	raw := `{
		"chapter": {
			"title": "From Setup To Tools",
			"openingLine": "The year started scattered, then settled into clearer foundations.",
			"body": [
				"Early on the work was setup and cleanup. Pieces moved between repos before any one project took shape.",
				"By the middle stretch the focus narrowed to Katha, Litmus and George Encryptor. Each got a clearer first-run path.",
				"The pattern was patience: stop adding surface, finish the entry points. The tools started to feel like tools."
			],
			"closingLine": null,
			"tags": ["katha", "litmus", "george encryptor"],
			"carryForward": {
				"version": 2,
				"whatMovedForward": "Setup wizards and bootstrappers tightened across Katha, Litmus, and George Encryptor.",
				"whyItMattered": "First-run paths matter most because that is where most users decide to stay or leave.",
				"whatToContinue": "Wire the SFTP key flow into the George Encryptor onboarding next."
			}
		}
	}`

	ch, err := parseChapterLLMOutput(raw, 1, "year_to_date")
	if err != nil {
		t.Fatalf("expected soft-handled parse, got err=%v", err)
	}
	if ch.CarryForward == nil {
		t.Fatal("expected carryForward stub to exist after parse")
	}
	if ch.CarryForward.Version != domain.CarryForwardVersionV2 {
		t.Fatalf("expected carryForward.Version=v2 stub, got %d", ch.CarryForward.Version)
	}
	if !ch.CarryForward.IsCarryForwardV2() {
		t.Fatal("expected carryForward to report v2")
	}
	if strings.TrimSpace(ch.Title) == "" || len(ch.Body) == 0 {
		t.Fatalf("expected title and body to round-trip: title=%q bodyLen=%d", ch.Title, len(ch.Body))
	}
}

// TestParseChapterLLMOutput_YTDProperShapeRoundTrips locks in that a correctly shaped YTD carryForward
// also passes parse and reaches downstream stages with its YTD fields preserved.
func TestParseChapterLLMOutput_YTDProperShapeRoundTrips(t *testing.T) {
	raw := `{
		"chapter": {
			"title": "From Setup To Tools",
			"openingLine": "The year started scattered, then settled into clearer foundations.",
			"body": [
				"Early on the work was setup and cleanup.",
				"By the middle stretch the focus narrowed.",
				"The tools started to feel like tools."
			],
			"closingLine": null,
			"tags": ["katha", "litmus"],
			"carryForward": {
				"version": 2,
				"oneSentence": "Across the year the work moved from scattered cleanup into clearer first-run paths.",
				"whatMovedForwardLines": [
					"Katha first-run wizard",
					"Litmus graph view modes",
					"George Encryptor SFTP service"
				],
				"whatThisSays": "First-run paths got serious treatment across the local tools.",
				"whatToContinue": "Wire the SFTP key flow into the George Encryptor onboarding next."
			}
		}
	}`

	ch, err := parseChapterLLMOutput(raw, 1, "year_to_date")
	if err != nil {
		t.Fatalf("expected parse to succeed, got err=%v", err)
	}
	cf := ch.CarryForward
	if cf == nil || !cf.IsCarryForwardV2() {
		t.Fatal("expected v2 carryForward")
	}
	if strings.TrimSpace(cf.OneSentence) == "" {
		t.Fatal("expected oneSentence to round-trip")
	}
	if len(cf.WhatMovedForwardLines) != 3 {
		t.Fatalf("expected 3 whatMovedForwardLines, got %d", len(cf.WhatMovedForwardLines))
	}
	if strings.TrimSpace(cf.WhatThisSays) == "" || strings.TrimSpace(cf.WhatToContinue) == "" {
		t.Fatal("expected whatThisSays/whatToContinue to round-trip")
	}
}

func TestParseChapterLLMOutput_YTDTwoMovedForwardLinesRoundTrips(t *testing.T) {
	raw := `{
		"chapter": {
			"title": "Compact Year Arc",
			"openingLine": "The year narrowed to a few strong tool threads.",
			"body": [
				"First paragraph with two sentences on the main theme.",
				"Second paragraph stays concrete on the same theme.",
				"Third paragraph closes without inventing impact."
			],
			"closingLine": null,
			"tags": ["katha", "litmus"],
			"carryForward": {
				"version": 2,
				"oneSentence": "Across the year the work moved from scattered cleanup into clearer first-run paths.",
				"whatMovedForwardLines": [
					"Katha first-run wizard",
					"Litmus graph view modes"
				],
				"whatThisSays": "First-run paths got serious treatment across the local tools.",
				"whatToContinue": "Wire the SFTP key flow into the George Encryptor onboarding next."
			}
		}
	}`

	ch, err := parseChapterLLMOutput(raw, 1, "year_to_date")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if n := len(ch.CarryForward.WhatMovedForwardLines); n != 2 {
		t.Fatalf("expected 2 whatMovedForwardLines, got %d", n)
	}
}

func TestSynthesizeThreadFromCarryForward_usesOneSentence(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Version:     domain.CarryForwardVersionV2,
		OneSentence: "April leaned hard into Katha writer flow.",
	}
	th := SynthesizeThreadFromCarryForward(cf)
	if strings.TrimSpace(th.Summary) != cf.OneSentence {
		t.Fatalf("summary=%q want oneSentence", th.Summary)
	}
}
