package pipeline

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStage3JSONSchema_RequiredKeysAreCanonicalOnly(t *testing.T) {
	t.Parallel()
	var schema map[string]interface{}
	if err := json.Unmarshal(ollamaStage3JSONSchema, &schema); err != nil {
		t.Fatal(err)
	}
	req, _ := schema["required"].([]interface{})
	got := make(map[string]bool)
	for _, r := range req {
		got[r.(string)] = true
	}
	if !got["title"] || !got["storyType"] || !got["storyParagraphs"] {
		t.Fatalf("required=%v", req)
	}
	if got["opening"] || got["summary"] || got["narrativeSummary"] || got["tags"] || got["repoMentions"] {
		t.Fatalf("schema should not require legacy or optional fields, required=%v", req)
	}
}

func TestParseModelOutput_QwenCanonicalMultiRepoNoOpening(t *testing.T) {
	t.Parallel()
	raw := `{
  "title": "A Few Things Finally Clicked",
  "storyType": "multi_repo_chapter",
  "storyParagraphs": [
    "The week moved across Katha, ai-playbook, and george-encryptor, with most of the work tightening how local generation becomes a readable chapter.",
    "Katha carried the main thread, while ai-playbook and george-encryptor added smaller setup and workflow pieces around the edges.",
    "The result was less about one big feature and more about making the system feel less fragile."
  ],
  "tags": ["github", "local ai", "setup"],
  "repoMentions": [
    { "repo": "acltabontabon/Katha", "mention": "local generation and story rendering work" },
    { "repo": "acltabontabon/ai-playbook", "mention": "supporting setup work" },
    { "repo": "acltabontabon/george-encryptor", "mention": "workflow and encryption-related updates" }
  ]
}`
	out, _, _, err := parseModelOutput(raw, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(trimParagraphList(out.StoryParagraphs)) != 3 {
		t.Fatalf("paragraphs=%d", len(out.StoryParagraphs))
	}
	if strings.TrimSpace(out.Opening) != "" {
		t.Fatalf("expected empty opening before downstream compose, got %q", out.Opening)
	}
}

func TestParseModelOutput_FallbackFromStoryString(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","storyType":"focused_chapter","story":"First block here.\n\nSecond block follows with repo acme/z detail."}`
	out, _, _, err := parseModelOutput(raw, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(trimParagraphList(out.StoryParagraphs)) < 1 {
		t.Fatalf("got %#v", out.StoryParagraphs)
	}
}

func TestParseModelOutput_FallbackFromNarrativeArray(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","storyType":"focused_chapter","narrative":["Alpha paragraph with concrete work in acme/a.","Beta paragraph continues the thread in acme/b."]}`
	out, _, _, err := parseModelOutput(raw, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(trimParagraphList(out.StoryParagraphs)) != 2 {
		t.Fatalf("got %#v", out.StoryParagraphs)
	}
}

func TestParseModelOutput_FallbackOpeningOnly(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","storyType":"focused_chapter","opening":"One sentence about acme/r work. Two continues with enough concrete detail in the repository."}`
	out, _, _, err := parseModelOutput(raw, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(trimParagraphList(out.StoryParagraphs)) == 0 {
		t.Fatal("expected paragraphs from opening")
	}
}

func TestParseModelOutput_FallbackSummaryOnly(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","storyType":"focused_chapter","summary":"Summary line about acme/r with second sentence adding enough concrete detail for the week."}`
	out, _, _, err := parseModelOutput(raw, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(trimParagraphList(out.StoryParagraphs)) == 0 {
		t.Fatal("expected paragraphs from summary")
	}
}

func TestParseModelOutput_FallbackNarrativeSummaryOnly(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","storyType":"focused_chapter","narrativeSummary":"Narrative about acme/r with a follow-on sentence so the body clears validation gates cleanly here."}`
	out, _, _, err := parseModelOutput(raw, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(trimParagraphList(out.StoryParagraphs)) == 0 {
		t.Fatal("expected paragraphs from narrativeSummary")
	}
}
