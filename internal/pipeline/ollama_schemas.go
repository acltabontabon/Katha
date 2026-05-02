package pipeline

import "encoding/json"

// ollamaChapterJSONSchema: chapter + carryForward v2 work memory (version required; mode-specific fields filled in prompt).
var ollamaChapterJSONSchema = json.RawMessage(`{"type":"object","properties":{"chapter":{"type":"object","properties":{"title":{"type":"string"},"openingLine":{"type":"string"},"body":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}},"closingLine":{"type":["string","null"]},"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}},"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","maxItems":5,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version"]}},"required":["title","openingLine","body","closingLine","tags","carryForward"]}},"required":["chapter"]}`)

var ollamaRepairTitleJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"}},"required":["title"]}`)

var ollamaRepairOpeningJSONSchema = json.RawMessage(`{"type":"object","properties":{"openingLine":{"type":"string"}},"required":["openingLine"]}`)

var ollamaRepairBodyJSONSchema = json.RawMessage(`{"type":"object","properties":{"body":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}}},"required":["body"]}`)

var ollamaRepairClosingJSONSchema = json.RawMessage(`{"type":"object","properties":{"closingLine":{"type":["string","null"]}},"required":["closingLine"]}`)

var ollamaRepairTagsJSONSchema = json.RawMessage(`{"type":"object","properties":{"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}}},"required":["tags"]}`)

var ollamaRepairThreadJSONSchema = json.RawMessage(`{"type":"object","properties":{"label":{"type":"string"},"summary":{"type":"string"}},"required":["label","summary"]}`)

// ollamaRepairCarryForwardJSONSchema: carryForward v2 (same shape as generation).
var ollamaRepairCarryForwardJSONSchema = json.RawMessage(`{"type":"object","properties":{"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","maxItems":5,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version"]}},"required":["carryForward"]}`)

// ollamaPhraseHopJSONSchema: short phrases from noisy commit lines (2–4 words each).
var ollamaPhraseHopJSONSchema = json.RawMessage(`{"type":"object","properties":{"phrases":{"type":"array","minItems":1,"maxItems":4,"items":{"type":"string"}}},"required":["phrases"]}`)
