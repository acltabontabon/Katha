package source

import (
	"reflect"
	"testing"
)

func TestNonEmptyLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		block string
		want  []string
	}{
		{name: "empty", block: "", want: nil},
		{name: "only_blanks", block: "  \n\t\n  ", want: nil},
		{name: "simple", block: "a\nb", want: []string{"a", "b"}},
		{name: "trims", block: "  x  \n y ", want: []string{"x", "y"}},
		{name: "skips_empty_middle", block: "a\n\nb", want: []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := NonEmptyLines(tt.block)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("NonEmptyLines(%q) = %#v, want %#v", tt.block, got, tt.want)
			}
		})
	}
}

func TestCommaSeparatedTokensAcrossLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		block string
		want  []string
	}{
		{name: "empty", block: "", want: nil},
		{name: "single_line_commas", block: "a/b, c/d", want: []string{"a/b", "c/d"}},
		{name: "multiline", block: "g1/p1, g1/p2\ng2/p3", want: []string{"g1/p1", "g1/p2", "g2/p3"}},
		{name: "ignores_blank_lines", block: "a\n\n  \nb", want: []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := CommaSeparatedTokensAcrossLines(tt.block)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("CommaSeparatedTokensAcrossLines(%q) = %#v, want %#v", tt.block, got, tt.want)
			}
		})
	}
}
