package pipeline

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
)

// TestApplyClosingRepairResult covers the post-repair revalidation contract used by
// chapter_generate.go: a still-bad closing falls back to nil so the chapter does not fail
// on an optional flourish, while a clean repaired closing flows through unchanged.
func TestApplyClosingRepairResult(t *testing.T) {
	recent := []string{"Edges before headlines"}
	keep := "Tools became tools."
	cases := []struct {
		name    string
		in      *string
		recent  []string
		wantNil bool
		want    string
	}{
		{
			name:    "nil_passes_through",
			in:      nil,
			recent:  recent,
			wantNil: true,
		},
		{
			name:    "blank_string_falls_back_to_nil",
			in:      strPtr("   "),
			recent:  recent,
			wantNil: true,
		},
		{
			name:    "duplicates_recent_falls_back_to_nil",
			in:      strPtr("Edges before headlines"),
			recent:  recent,
			wantNil: true,
		},
		{
			name:    "near_paraphrase_of_recent_falls_back_to_nil",
			in:      strPtr("Edges before the headlines"),
			recent:  recent,
			wantNil: true,
		},
		{
			name:    "over_8_words_falls_back_to_nil",
			in:      strPtr("This closing line is far too long to be permitted."),
			recent:  nil,
			wantNil: true,
		},
		{
			name:   "clean_closing_flows_through",
			in:     strPtr(keep),
			recent: recent,
			want:   keep,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := applyClosingRepairResult(tc.in, tc.recent)
			if tc.wantNil {
				if got != nil {
					t.Fatalf("expected nil fallback, got %q", *got)
				}
				return
			}
			if got == nil {
				t.Fatalf("expected %q, got nil", tc.want)
			}
			if *got != tc.want {
				t.Fatalf("got %q want %q", *got, tc.want)
			}
		})
	}
}

// TestRepairCarryForwardSchemaForMode locks in that year_to_date selects the YTD-tightened repair schema
// (which prevented the 'whatToContinue empty' regression) while other modes keep the looser shared schema.
func TestRepairCarryForwardSchemaForMode(t *testing.T) {
	if got := repairCarryForwardSchemaForMode("year_to_date"); &got[0] != &ollamaRepairCarryForwardYTDJSONSchema[0] {
		// pointer-identity is brittle across rawMessage copies; fall back to byte equality
		if string(got) != string(ollamaRepairCarryForwardYTDJSONSchema) {
			t.Fatalf("year_to_date should select YTD repair schema")
		}
	}
	for _, mode := range []string{"chapter", "monthly_arc", "field_note", ""} {
		got := repairCarryForwardSchemaForMode(mode)
		if string(got) != string(ollamaRepairCarryForwardJSONSchema) {
			t.Fatalf("mode %q should select shared repair schema", mode)
		}
	}
}

// TestRepairCarryForwardYTDSchema_RequiresYTDFields asserts the JSON Schema contract that prevents
// the repair model from dropping required YTD carryForward fields. This is the schema-side guard
// that complements the per-line/per-field Go validation.
func TestRepairCarryForwardYTDSchema_RequiresYTDFields(t *testing.T) {
	var root map[string]any
	if err := json.Unmarshal(ollamaRepairCarryForwardYTDJSONSchema, &root); err != nil {
		t.Fatalf("schema must be valid JSON: %v", err)
	}
	props, _ := root["properties"].(map[string]any)
	cfWrap, _ := props["carryForward"].(map[string]any)
	cfReq, _ := cfWrap["required"].([]any)
	wantReq := []string{"version", "oneSentence", "whatMovedForwardLines", "whatThisSays"}
	got := map[string]bool{}
	for _, r := range cfReq {
		if s, ok := r.(string); ok {
			got[s] = true
		}
	}
	for _, want := range wantReq {
		if !got[want] {
			t.Fatalf("expected %q in carryForward.required, got %v", want, cfReq)
		}
	}
	cfProps, _ := cfWrap["properties"].(map[string]any)
	movedForward, _ := cfProps["whatMovedForwardLines"].(map[string]any)
	if min, _ := movedForward["minItems"].(float64); int(min) != 2 {
		t.Fatalf("expected whatMovedForwardLines.minItems=2, got %v", movedForward["minItems"])
	}
	if max, _ := movedForward["maxItems"].(float64); int(max) != 4 {
		t.Fatalf("expected whatMovedForwardLines.maxItems=4, got %v", movedForward["maxItems"])
	}
}

// TestBuildCarryForwardRepairPrompt_YTDIncludesAnchors verifies the YTD repair prompt contains the
// "Material anchors" line and at least one anchor token from the supplied fragments. Without this,
// qwen3:8b can return ungrounded whatMovedForwardLines bullets even after a repair.
func TestBuildCarryForwardRepairPrompt_YTDIncludesAnchors(t *testing.T) {
	cf := domain.ChapterCarryForward{
		Version:               domain.CarryForwardVersionV2,
		OneSentence:           "Across the year the work moved across local tools.",
		WhatMovedForwardLines: []string{"katha setup wizard"},
	}
	frags := []domain.MaterialFragment{
		{Source: "user/katha", Label: "Katha first run", Details: []string{"setup wizard ollama", "github integration"}},
		{Source: "user/litmus", Label: "Litmus graph view", Details: []string{"graph view modes"}},
	}
	prompt := buildCarryForwardRepairPrompt(cf, "main chapter text", "issues here", "year_to_date", `{"frag":1}`, frags)
	if !strings.Contains(prompt, "Material anchors") {
		t.Fatalf("expected Material anchors line, got: %s", prompt)
	}
	if !strings.Contains(prompt, "katha first run") && !strings.Contains(prompt, "setup wizard ollama") {
		t.Fatalf("expected at least one anchor token to appear in prompt, got: %s", prompt)
	}
	if !strings.Contains(prompt, "Writing mode: year_to_date") {
		t.Fatalf("expected writingMode line, got: %s", prompt)
	}
	if !strings.Contains(prompt, `"version":2`) {
		t.Fatalf("expected return-shape hint with version 2, got: %s", prompt)
	}
}

// TestBuildCarryForwardRepairPrompt_HandlesEmptyFrags ensures an empty fragments slice does not
// produce an empty anchors line that could confuse the model — instead it surfaces a fallback note.
func TestBuildCarryForwardRepairPrompt_HandlesEmptyFrags(t *testing.T) {
	cf := domain.ChapterCarryForward{Version: domain.CarryForwardVersionV2}
	prompt := buildCarryForwardRepairPrompt(cf, "chapter", "issues", "year_to_date", "{}", nil)
	if !strings.Contains(prompt, "(none — rely on materialJSON above)") {
		t.Fatalf("expected explicit empty-anchor fallback marker, got: %s", prompt)
	}
}

func TestBuildCarryForwardRepairPrompt_IncludesWhatToContinueHint(t *testing.T) {
	cf := domain.ChapterCarryForward{Version: domain.CarryForwardVersionV2}
	prompt := buildCarryForwardRepairPrompt(cf, "chapter", "carryForward.whatToContinue uses corporate filler", "chapter", "{}", nil)
	if !strings.Contains(prompt, "Priority:") || !strings.Contains(prompt, "whatToContinue") {
		t.Fatalf("expected WTC priority hint in prompt: %s", prompt)
	}
}

// TestRepairBodySchemaForMode locks in the YTD body repair schema selection: year_to_date must
// route to the tightened 2–3 paragraph schema so a body repair cannot re-emit four paragraphs
// while the YTD generator wants 2–3; other modes keep the shared 2–4 schema.
func TestRepairBodySchemaForMode(t *testing.T) {
	if got := repairBodySchemaForMode("year_to_date"); string(got) != string(ollamaRepairBodyYTDJSONSchema) {
		t.Fatalf("year_to_date should select YTD body repair schema")
	}
	for _, mode := range []string{"chapter", "monthly_arc", "field_note", ""} {
		got := repairBodySchemaForMode(mode)
		if string(got) != string(ollamaRepairBodyJSONSchema) {
			t.Fatalf("mode %q should select shared body repair schema", mode)
		}
	}
}

// TestRepairBodyYTDSchema_BodyMaxThreeParagraphs asserts the JSON Schema contract that prevents
// the repair model from emitting four body paragraphs in YTD mode.
func TestRepairBodyYTDSchema_BodyMaxThreeParagraphs(t *testing.T) {
	var root map[string]any
	if err := json.Unmarshal(ollamaRepairBodyYTDJSONSchema, &root); err != nil {
		t.Fatalf("schema must be valid JSON: %v", err)
	}
	props, _ := root["properties"].(map[string]any)
	body, _ := props["body"].(map[string]any)
	if min, _ := body["minItems"].(float64); int(min) != 2 {
		t.Fatalf("expected body.minItems=2, got %v", body["minItems"])
	}
	if max, _ := body["maxItems"].(float64); int(max) != 3 {
		t.Fatalf("expected body.maxItems=3, got %v", body["maxItems"])
	}
	req, _ := root["required"].([]any)
	if len(req) != 1 {
		t.Fatalf("expected exactly one required key, got %v", req)
	}
	if s, _ := req[0].(string); s != "body" {
		t.Fatalf("expected required[0]=body, got %v", req[0])
	}
}

// TestBuildBodyRepairPrompt_YTDStatesNewYTDRules verifies the YTD body repair prompt mirrors the
// new validateBodyYTD rule so the model is told to write the same shape we are about to validate.
// Without this the repair would re-emit per-paragraph 2–4 sentences and fail validation again.
func TestBuildBodyRepairPrompt_YTDStatesNewYTDRules(t *testing.T) {
	frags := []domain.MaterialFragment{
		{Source: "user/katha", Label: "Katha first run", Details: []string{"setup wizard ollama", "github integration"}},
		{Source: "user/litmus", Label: "Litmus graph view", Details: []string{"graph view modes"}},
	}
	paras := []string{"old paragraph one.", "old paragraph two."}
	prompt := buildBodyRepairPrompt(paras, "body: paragraph too long for year_to_date (max 5 sentences)", "year_to_date", `{"frag":1}`, frags)
	wants := []string{
		"2–3 compact paragraphs",
		"Total body sentence count 4–9",
		"A 1-sentence paragraph is acceptable",
		"no paragraph longer than 5 sentences",
		"Material anchors",
		`Return JSON only: {"body":["..."]}`,
	}
	for _, w := range wants {
		if !strings.Contains(prompt, w) {
			t.Fatalf("expected YTD body repair prompt to contain %q, got: %s", w, prompt)
		}
	}
	if !strings.Contains(prompt, "katha first run") && !strings.Contains(prompt, "setup wizard ollama") {
		t.Fatalf("expected at least one anchor token to appear in YTD body repair prompt, got: %s", prompt)
	}
}

// TestBuildBodyRepairPrompt_YTDHandlesEmptyFrags ensures the YTD body repair prompt still surfaces
// an explicit empty-anchor marker rather than dangling whitespace when the caller has no fragments.
func TestBuildBodyRepairPrompt_YTDHandlesEmptyFrags(t *testing.T) {
	prompt := buildBodyRepairPrompt(nil, "issues", "year_to_date", "{}", nil)
	if !strings.Contains(prompt, "(none — rely on materialJSON above)") {
		t.Fatalf("expected explicit empty-anchor fallback marker in YTD body repair prompt, got: %s", prompt)
	}
}

// TestBuildBodyRepairPrompt_NonYTDUnchanged guards against the YTD rebalance leaking into the
// chapter / monthly_arc / field_note repair prompt. The non-YTD branch must keep the existing
// 2–4 paragraphs / per-paragraph 2–4 sentence wording.
func TestBuildBodyRepairPrompt_NonYTDUnchanged(t *testing.T) {
	frags := []domain.MaterialFragment{
		{Source: "user/katha", Label: "Katha first run", Details: []string{"setup wizard ollama"}},
	}
	paras := []string{"old paragraph one.", "old paragraph two."}
	prompt := buildBodyRepairPrompt(paras, "issues", "chapter", `{"frag":1}`, frags)
	wants := []string{
		"2–4 paragraphs",
		"each paragraph 2–4 sentences",
		"Writing mode: chapter",
		"Material anchors",
	}
	for _, w := range wants {
		if !strings.Contains(prompt, w) {
			t.Fatalf("expected non-YTD body repair prompt to contain %q, got: %s", w, prompt)
		}
	}
	if strings.Contains(prompt, "Total body sentence count 4–9") || strings.Contains(prompt, "1-sentence paragraph is acceptable") {
		t.Fatalf("non-YTD body repair prompt must not include YTD-specific wording, got: %s", prompt)
	}
}
