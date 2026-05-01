package domain

// NormalizationDiagnostics records content removed during payload normalization (developer-facing).
type NormalizationDiagnostics struct {
	RemovedDuplicateParagraphs     int      `json:"removedDuplicateParagraphs"`
	RemovedNearDuplicateParagraphs int      `json:"removedNearDuplicateParagraphs"`
	RemovedDuplicateListItems      int      `json:"removedDuplicateListItems"`
	FieldsChanged                  []string `json:"fieldsChanged,omitempty"`
	RemovedContentPreviews         []string `json:"removedContentPreviews,omitempty"` // max ~200 runes each
}
