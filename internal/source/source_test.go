package source_test

import (
	"testing"

	"github.com/acltabontabon/katha/internal/source"
	srcgh "github.com/acltabontabon/katha/internal/source/github"
	srcgl "github.com/acltabontabon/katha/internal/source/gitlab"
)

func TestProviderInterfaceImplemented(t *testing.T) {
	t.Helper()
	var _ source.Provider = (*srcgh.Provider)(nil)
	var _ source.Provider = (*srcgl.Provider)(nil)
}
