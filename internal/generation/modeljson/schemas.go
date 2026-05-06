package modeljson

import "encoding/json"

var ChapterJSONSchema = json.RawMessage(`{"type":"object","properties":{"chapter":{"type":"object","properties":{"title":{"type":"string"},"openingLine":{"type":"string"},"body":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}},"closingLine":{"type":["string","null"]},"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}},"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","maxItems":5,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version"]}},"required":["title","openingLine","body","closingLine","tags","carryForward"]}},"required":["chapter"]}`)

var ChapterYTDJSONSchema = json.RawMessage(`{"type":"object","properties":{"chapter":{"type":"object","properties":{"title":{"type":"string"},"openingLine":{"type":"string"},"body":{"type":"array","minItems":2,"maxItems":3,"items":{"type":"string"}},"closingLine":{"type":["string","null"]},"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}},"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version","oneSentence","whatMovedForwardLines","whatThisSays","whatToContinue"]}},"required":["title","openingLine","body","closingLine","tags","carryForward"]}},"required":["chapter"]}`)

var RepairTitleJSONSchema = json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"}},"required":["title"]}`)

var RepairOpeningJSONSchema = json.RawMessage(`{"type":"object","properties":{"openingLine":{"type":"string"}},"required":["openingLine"]}`)

var RepairBodyJSONSchema = json.RawMessage(`{"type":"object","properties":{"body":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}}},"required":["body"]}`)

var RepairBodyYTDJSONSchema = json.RawMessage(`{"type":"object","properties":{"body":{"type":"array","minItems":2,"maxItems":3,"items":{"type":"string"}}},"required":["body"]}`)

var RepairClosingJSONSchema = json.RawMessage(`{"type":"object","properties":{"closingLine":{"type":["string","null"]}},"required":["closingLine"]}`)

var RepairTagsJSONSchema = json.RawMessage(`{"type":"object","properties":{"tags":{"type":"array","minItems":2,"maxItems":5,"items":{"type":"string"}}},"required":["tags"]}`)

var RepairThreadJSONSchema = json.RawMessage(`{"type":"object","properties":{"label":{"type":"string"},"summary":{"type":"string"}},"required":["label","summary"]}`)

var RepairCarryForwardJSONSchema = json.RawMessage(`{"type":"object","properties":{"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","maxItems":5,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version"]}},"required":["carryForward"]}`)

var RepairCarryForwardYTDJSONSchema = json.RawMessage(`{"type":"object","properties":{"carryForward":{"type":"object","properties":{"version":{"type":"integer"},"takeaway":{"type":"string"},"keepGoingWith":{"type":"array","maxItems":4,"items":{"type":"string"}},"whatMovedForward":{"type":"string"},"whyItMattered":{"type":"string"},"whatToContinue":{"type":"string"},"oneSentence":{"type":"string"},"whatMovedForwardLines":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"}},"whatThisSays":{"type":"string"}},"required":["version","oneSentence","whatMovedForwardLines","whatThisSays"]}},"required":["carryForward"]}`)

var PhraseHopJSONSchema = json.RawMessage(`{"type":"object","properties":{"phrases":{"type":"array","minItems":1,"maxItems":4,"items":{"type":"string"}}},"required":["phrases"]}`)

func ChapterGenerateFormat(yearToDate bool) json.RawMessage {
	if yearToDate {
		return ChapterYTDJSONSchema
	}
	return ChapterJSONSchema
}

func ChapterRepairSchema(yearToDate bool) json.RawMessage {
	return ChapterGenerateFormat(yearToDate)
}
