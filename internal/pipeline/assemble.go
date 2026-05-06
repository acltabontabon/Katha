package pipeline

import "github.com/acltabontabon/katha/internal/domain"

// AssemblePersistedKatha fills Range, Source, and Generation metadata on a generated
// chapter so persistence and DTO mapping receive canonical values (not Go zero times).
func AssemblePersistedKatha(
	ra domain.RangeActivity,
	ch domain.ChapterNarrative,
	mat domain.ChapterMaterial,
	src domain.ChapterSourceTouched,
	diag domain.GenerationDiagnostics,
) domain.Katha {
	return domain.Katha{
		Range:    ra.Range,
		Source:   src,
		Chapter:  ch,
		Material: mat,
		Generation: domain.GenerationInfo{
			Provider:    diag.Provider,
			ModelName:   diag.ModelName,
			Endpoint:    diag.Endpoint,
			Diagnostics: diag,
		},
	}
}
