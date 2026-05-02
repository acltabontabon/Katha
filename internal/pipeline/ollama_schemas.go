package pipeline

import "encoding/json"

// ollamaChapterJSONSchema: model returns chapter prose + material.thread only (fragments are deterministic).
var ollamaChapterJSONSchema = json.RawMessage(`{"type":"object","properties":{"chapter":{"type":"object","properties":{"title":{"type":"string"},"openingLine":{"type":"string"},"body":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}},"closingLine":{"type":["string","null"]},"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}}},"required":["title","openingLine","body","closingLine","tags"]},"material":{"type":"object","properties":{"thread":{"type":"object","properties":{"label":{"type":"string"},"summary":{"type":"string"}},"required":["label","summary"]}},"required":["thread"]}},"required":["chapter","material"]}`)

var ollamaRepairTitleJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"}},"required":["title"]}`)

var ollamaRepairOpeningJSONSchema = json.RawMessage(`{"type":"object","properties":{"openingLine":{"type":"string"}},"required":["openingLine"]}`)

var ollamaRepairBodyJSONSchema = json.RawMessage(`{"type":"object","properties":{"body":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}}},"required":["body"]}`)

var ollamaRepairClosingJSONSchema = json.RawMessage(`{"type":"object","properties":{"closingLine":{"type":["string","null"]}},"required":["closingLine"]}`)

var ollamaRepairTagsJSONSchema = json.RawMessage(`{"type":"object","properties":{"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}}},"required":["tags"]}`)

var ollamaRepairThreadJSONSchema = json.RawMessage(`{"type":"object","properties":{"label":{"type":"string"},"summary":{"type":"string"}},"required":["label","summary"]}`)

// ollamaPhraseHopJSONSchema: short phrases from noisy commit lines (2–4 words each).
var ollamaPhraseHopJSONSchema = json.RawMessage(`{"type":"object","properties":{"phrases":{"type":"array","minItems":1,"maxItems":4,"items":{"type":"string"}}},"required":["phrases"]}`)
