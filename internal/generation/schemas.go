package generation

import (
	"encoding/json"

	"github.com/acltabontabon/katha/internal/generation/modeljson"
)

// OllamaChapterGenerateFormat returns the Ollama `format` JSON schema for the primary chapter generation call.
func OllamaChapterGenerateFormat(yearToDate bool) json.RawMessage {
	return modeljson.ChapterGenerateFormat(yearToDate)
}

// OllamaChapterRepairSchema is the schema passed to RepairJSON so repaired output matches generation shape.
func OllamaChapterRepairSchema(yearToDate bool) json.RawMessage {
	return modeljson.ChapterRepairSchema(yearToDate)
}

// RepairClosingLineSchema is the JSON schema for a targeted closingLine-only model repair.
func RepairClosingLineSchema() json.RawMessage {
	return modeljson.RepairClosingJSONSchema
}

// RepairTitleSchema is the JSON schema for a targeted chapter title-only model repair.
func RepairTitleSchema() json.RawMessage {
	return modeljson.RepairTitleJSONSchema
}
