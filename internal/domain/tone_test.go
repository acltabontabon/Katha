package domain

import "testing"

func TestNormalizeTone_AlwaysReflective(t *testing.T) {
	inputs := []string{"", "  ", "CLEAR", "playful", "unknown-mode", "Reflective"}
	for _, in := range inputs {
		if got := NormalizeTone(in); got != ToneReflective {
			t.Errorf("NormalizeTone(%q) = %q, want reflective", in, got)
		}
	}
}

func TestEffectiveTone_AlwaysReflective(t *testing.T) {
	for _, in := range []ToneMode{"", TonePlayful, ToneClear, ToneCasual, ToneReflective, ToneMode("weird")} {
		if got := EffectiveTone(in); got != ToneReflective {
			t.Errorf("EffectiveTone(%q) = %q, want reflective", in, got)
		}
	}
}
