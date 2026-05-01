package pipeline

import "encoding/json"

// JSON Schema payloads for Ollama /api/generate "format" (structured outputs).
// Keep each schema small; align with story_json_normalize parsers.

// Required keys kept minimal: parsers default missing arrays via normalizeStringSlice.
var ollamaStage1JSONSchema = json.RawMessage(`{"type":"object","properties":{"repo":{"type":"string"},"plainEnglishSummary":{"type":"string"},"themes":{"type":"array","items":{"type":"string"}},"notableChanges":{"type":"array","items":{"type":"string"}},"problemsSuggestedByActivity":{"type":"array","items":{"type":"string"}},"frictionSignals":{"type":"array","items":{"type":"string"}},"evidence":{"type":"array","items":{"type":"string"}}},"required":["repo","plainEnglishSummary"]}`)

var ollamaStage2JSONSchema = json.RawMessage(`{"type":"object","properties":{"periodSummary":{"type":"string"},"dominantThemes":{"type":"array","items":{"type":"string"}},"storyType":{"type":"string","enum":["chapter","short_note"]},"mainThread":{"type":"string"},"tensionOrFriction":{"type":"string"},"whatChanged":{"type":"string"},"narrativeWhyItMatters":{"type":"string"},"concreteEvidence":{"type":"string"},"avoidOverstating":{"type":"string"},"paragraphPlan":{"type":"string"},"topProjects":{"type":"array","items":{"type":"object","properties":{"repo":{"type":"string"},"summary":{"type":"string"},"whyItMatters":{"type":"string"},"activityCount":{"type":"number"},"evidence":{"type":"array","items":{"type":"string"}}},"required":["repo","summary","whyItMatters","activityCount","evidence"]}},"keyMoments":{"type":"array","items":{"type":"string"}},"problemsSolved":{"type":"array","items":{"type":"string"}},"frictionPoints":{"type":"array","items":{"type":"string"}},"learnings":{"type":"array","items":{"type":"string"}},"nextFocus":{"type":"array","items":{"type":"string"}}},"required":["periodSummary","dominantThemes","storyType"]}`)

// Stage 3 uses string topProjects lines (owner/repo — summary) per compact prompt.
var ollamaStage3JSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"},"subtitle":{"type":"string"},"storyHook":{"type":"string"},"storyExecution":{"type":"string"},"storyReflection":{"type":"string"},"storyMeaning":{"type":"string"},"topProjects":{"type":"array","items":{"type":"string"}},"keyMoments":{"type":"array","items":{"type":"string"}},"problemsSolved":{"type":"array","items":{"type":"string"}},"frictionPoints":{"type":"array","items":{"type":"string"}},"learnings":{"type":"array","items":{"type":"string"}},"performanceReviewNotes":{"type":"array","items":{"type":"string"}},"nextChapter":{"type":"array","items":{"type":"string"}},"themes":{"type":"array","items":{"type":"string"}}},"required":["title","storyHook","storyExecution","storyReflection","storyMeaning","topProjects","keyMoments","problemsSolved","frictionPoints","learnings","performanceReviewNotes","nextChapter","themes"]}`)

// ollamaStage3ShortNoteJSONSchema is used when Stage 2 clamps storyType to short_note.
var ollamaStage3ShortNoteJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"},"subtitle":{"type":"string"},"storyHook":{"type":"string"},"storyExecution":{"type":"string"},"storyReflection":{"type":"string"},"storyMeaning":{"type":"string"},"topProjects":{"type":"array","items":{"type":"string"}},"keyMoments":{"type":"array","items":{"type":"string"}},"problemsSolved":{"type":"array","items":{"type":"string"}},"frictionPoints":{"type":"array","items":{"type":"string"}},"learnings":{"type":"array","items":{"type":"string"}},"performanceReviewNotes":{"type":"array","items":{"type":"string"}},"nextChapter":{"type":"array","items":{"type":"string"}},"themes":{"type":"array","items":{"type":"string"}}},"required":["title","storyHook","topProjects","keyMoments","themes","problemsSolved","frictionPoints","learnings","nextChapter"]}`)

var ollamaRepairTitleJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"}},"required":["title"]}`)

var ollamaRepairStoryHookJSONSchema = json.RawMessage(`{"type":"object","properties":{"storyHook":{"type":"string"}},"required":["storyHook"]}`)

var ollamaRepairStoryReflectionJSONSchema = json.RawMessage(`{"type":"object","properties":{"storyReflection":{"type":"string"}},"required":["storyReflection"]}`)

var ollamaRepairStoryMeaningJSONSchema = json.RawMessage(`{"type":"object","properties":{"storyMeaning":{"type":"string"}},"required":["storyMeaning"]}`)

// ollamaTinyJournalJSONSchema is used for very low-activity weeks (single-call path).
var ollamaTinyJournalJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"},"story":{"type":"string"},"themes":{"type":"array","items":{"type":"string"}},"highlights":{"type":"array","items":{"type":"string"}},"topProjects":{"type":"array","items":{"type":"string"}},"notesForLater":{"type":"array","items":{"type":"string"}}},"required":["title","story"]}`)
