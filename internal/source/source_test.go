package source_test

import (
	"testing"

	"Katha/internal/source"
	srcgh "Katha/internal/source/github"
	srcgl "Katha/internal/source/gitlab"
)

func TestProviderInterfaceImplemented(t *testing.T) {
	t.Helper()
	var _ source.Provider = (*srcgh.Provider)(nil)
	var _ source.Provider = (*srcgl.Provider)(nil)
}
