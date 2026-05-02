package generation

import "encoding/json"

// ollamaChapterJSONSchema: chapter + carryForward v2 work memory (version required; mode-specific fields filled in prompt).
var ollamaChapterJSONSchema = json.RawMessage(`{"type":"object","properties":{"chapter":{"type":"object","properties":{"title":{"type":"string"},"openingLine":{"type":"string"},"body":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}},"closingLine":{"type":["string","null"]},"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}},"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","maxItems":5,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version"]}},"required":["title","openingLine","body","closingLine","tags","carryForward"]}},"required":["chapter"]}`)

// OllamaChapterGenerateFormat returns the Ollama `format` JSON schema for the primary chapter generation call.
func OllamaChapterGenerateFormat(yearToDate bool) json.RawMessage {
	if yearToDate {
		return ollamaChapterYTDJSONSchema
	}
	return ollamaChapterJSONSchema
}

// OllamaChapterRepairSchema is the schema passed to RepairJSON so repaired output matches generation shape.
func OllamaChapterRepairSchema(yearToDate bool) json.RawMessage {
	return OllamaChapterGenerateFormat(yearToDate)
}

// ollamaChapterYTDJSONSchema is the year_to_date variant: body capped at 3 paragraphs to keep year chapters compact,
// and carryForward requires YTD-mode fields. whatMovedForwardLines allows 2–4 items (quality over count; validation
// requires a third line only when the compressed brief has 3+ theme fragments).
var ollamaChapterYTDJSONSchema = json.RawMessage(`{"type":"object","properties":{"chapter":{"type":"object","properties":{"title":{"type":"string"},"openingLine":{"type":"string"},"body":{"type":"array","minItems":2,"maxItems":3,"items":{"type":"string"}},"closingLine":{"type":["string","null"]},"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}},"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version","oneSentence","whatMovedForwardLines","whatThisSays","whatToContinue"]}},"required":["title","openingLine","body","closingLine","tags","carryForward"]}},"required":["chapter"]}`)

var ollamaRepairTitleJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"}},"required":["title"]}`)

var ollamaRepairOpeningJSONSchema = json.RawMessage(`{"type":"object","properties":{"openingLine":{"type":"string"}},"required":["openingLine"]}`)

var ollamaRepairBodyJSONSchema = json.RawMessage(`{"type":"object","properties":{"body":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}}},"required":["body"]}`)

// ollamaRepairBodyYTDJSONSchema mirrors ollamaChapterYTDJSONSchema.body so a YTD body repair
// cannot re-emit four paragraphs while a year_to_date chapter wants 2–3.
var ollamaRepairBodyYTDJSONSchema = json.RawMessage(`{"type":"object","properties":{"body":{"type":"array","minItems":2,"maxItems":3,"items":{"type":"string"}}},"required":["body"]}`)

var ollamaRepairClosingJSONSchema = json.RawMessage(`{"type":"object","properties":{"closingLine":{"type":["string","null"]}},"required":["closingLine"]}`)

var ollamaRepairTagsJSONSchema = json.RawMessage(`{"type":"object","properties":{"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}}},"required":["tags"]}`)

var ollamaRepairThreadJSONSchema = json.RawMessage(`{"type":"object","properties":{"label":{"type":"string"},"summary":{"type":"string"}},"required":["label","summary"]}`)

// ollamaRepairCarryForwardJSONSchema: carryForward v2 (same shape as generation).
var ollamaRepairCarryForwardJSONSchema = json.RawMessage(`{"type":"object","properties":{"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","maxItems":5,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version"]}},"required":["carryForward"]}`)

// ollamaRepairCarryForwardYTDJSONSchema requires core YTD fields; whatToContinue is optional so repair
// may clear it when only generic corporate phrasing fits.
var ollamaRepairCarryForwardYTDJSONSchema = json.RawMessage(`{"type":"object","properties":{"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version","oneSentence","whatMovedForwardLines","whatThisSays"]}},"required":["carryForward"]}`)

// ollamaPhraseHopJSONSchema: short phrases from noisy commit lines (2–4 words each).
var ollamaPhraseHopJSONSchema = json.RawMessage(`{"type":"object","properties":{"phrases":{"type":"array","minItems":1,"maxItems":4,"items":{"type":"string"}}},"required":["phrases"]}`)

// RepairClosingLineSchema is the JSON schema for a targeted closingLine-only model repair.
func RepairClosingLineSchema() json.RawMessage {
	return ollamaRepairClosingJSONSchema
}

// RepairTitleSchema is the JSON schema for a targeted chapter title-only model repair.
func RepairTitleSchema() json.RawMessage {
	return ollamaRepairTitleJSONSchema
}
