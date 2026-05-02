package yearbrief

import (
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestBuildYearBrief(t *testing.T) {
	ra := domain.RangeActivity{
		Activities: []domain.NormalizedActivity{
			{Repo: "repo1", Summary: "Summary 1"},
		},
	}
	yb, src, diag := BuildYearBrief(ra, "github")
	_ = yb
	_ = src
	_ = diag
}
