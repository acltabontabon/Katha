package pipeline

import "encoding/json"

// JSON Schema payloads for Ollama /api/generate "format" (structured outputs).
// Keep each schema small; align with story_json_normalize parsers.

// Required keys kept minimal: parsers default missing arrays via normalizeStringSlice.
var ollamaStage1JSONSchema = json.RawMessage(`{"type":"object","properties":{"repo":{"type":"string"},"plainEnglishSummary":{"type":"string"},"themes":{"type":"array","items":{"type":"string"}},"notableChanges":{"type":"array","items":{"type":"string"}},"problemsSuggestedByActivity":{"type":"array","items":{"type":"string"}},"frictionSignals":{"type":"array","items":{"type":"string"}},"evidence":{"type":"array","items":{"type":"string"}}},"required":["repo","plainEnglishSummary"]}`)

// ollamaStage2JSONSchema is a compact narrative plan (no final prose, no topProjects blob).
var ollamaStage2JSONSchema = json.RawMessage(`{"type":"object","properties":{"storyType":{"type":"string","enum":["short_note","focused_chapter","multi_repo_chapter"]},"mainThread":{"type":"string"},"primaryRepo":{"type":"string"},"supportingRepoMentions":{"type":"array","maxItems":12,"items":{"type":"object","properties":{"repo":{"type":"string"},"mention":{"type":"string"}},"required":["repo","mention"]}},"mustMentionRepos":{"type":"array","items":{"type":"string"}},"keyEvidence":{"type":"array","maxItems":6,"items":{"type":"string"}},"reflectionAngle":{"type":"string"},"avoidOverstating":{"type":"array","maxItems":3,"items":{"type":"string"}},"titleDirection":{"type":"string"},"titleSeeds":{"type":"array","maxItems":5,"items":{"type":"string"}}},"required":["storyType","mainThread","primaryRepo"]}`)

// Stage 3 now focuses only on the core story (tags/repoMentions optional; normalizer defaults empty slices).
var ollamaStage3JSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"},"storyType":{"type":"string","enum":["short_note","focused_chapter","multi_repo_chapter"]},"storyParagraphs":{"type":"array","minItems":1,"maxItems":5,"items":{"type":"string"}},"tags":{"type":"array","items":{"type":"string"}},"repoMentions":{"type":"array","items":{"type":"object","properties":{"repo":{"type":"string"},"mention":{"type":"string"}},"required":["repo","mention"]}},"otherRepositoriesSummary":{"type":"object","properties":{"count":{"type":"integer"},"repositories":{"type":"array","items":{"type":"string"}},"summary":{"type":"string"}}}},"required":["title","storyType","storyParagraphs"]}`)

// ollamaStage3ShortNoteJSONSchema is used when Stage 2 clamps storyType to short_note.
var ollamaStage3ShortNoteJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"},"storyType":{"type":"string","enum":["short_note"]},"storyParagraphs":{"type":"array","minItems":1,"maxItems":1,"items":{"type":"string"}},"tags":{"type":"array","items":{"type":"string"}},"repoMentions":{"type":"array","items":{"type":"object","properties":{"repo":{"type":"string"},"mention":{"type":"string"}},"required":["repo","mention"]}}},"required":["title","storyType","storyParagraphs"]}`)

var ollamaRepairTitleJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"}},"required":["title"]}`)

var ollamaRepairStoryHookJSONSchema = json.RawMessage(`{"type":"object","properties":{"storyHook":{"type":"string"}},"required":["storyHook"]}`)

var ollamaRepairStoryReflectionJSONSchema = json.RawMessage(`{"type":"object","properties":{"storyReflection":{"type":"string"}},"required":["storyReflection"]}`)

var ollamaRepairStoryMeaningJSONSchema = json.RawMessage(`{"type":"object","properties":{"storyMeaning":{"type":"string"}},"required":["storyMeaning"]}`)

// ollamaTinyJournalJSONSchema is used for very low-activity weeks (single-call path).
var ollamaTinyJournalJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"},"story":{"type":"string"},"themes":{"type":"array","items":{"type":"string"}},"highlights":{"type":"array","items":{"type":"string"}},"topProjects":{"type":"array","items":{"type":"string"}},"notesForLater":{"type":"array","items":{"type":"string"}}},"required":["title","story"]}`)
