package domain

import "testing"

func TestNormalizeTone(t *testing.T) {
	tests := []struct {
		in   string
		want ToneMode
	}{
		{"", ToneClear},
		{"  ", ToneClear},
		{"CLEAR", ToneClear},
		{"clear", ToneClear},
		{"Reflective", ToneReflective},
		{"CASUAL", ToneCasual},
		{"playful", TonePlayful},
		{"unknown-mode", ToneClear},
	}
	for _, tt := range tests {
		if got := NormalizeTone(tt.in); got != tt.want {
			t.Errorf("NormalizeTone(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestEffectiveTone(t *testing.T) {
	if got := EffectiveTone(""); got != ToneClear {
		t.Fatalf("EffectiveTone(empty) = %q, want clear", got)
	}
	if got := EffectiveTone(TonePlayful); got != TonePlayful {
		t.Fatalf("EffectiveTone(playful) = %q", got)
	}
	if got := EffectiveTone(ToneMode("weird")); got != ToneClear {
		t.Fatalf("EffectiveTone(weird) = %q, want clear", got)
	}
}
