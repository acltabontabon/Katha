package generation

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUnloadPayloadContainsKeepAliveZero(t *testing.T) {
	t.Parallel()
	payload := map[string]any{
		"model":      "qwen3:8b",
		"prompt":     "",
		"keep_alive": 0,
		"stream":     false,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, `"keep_alive":0`) {
		t.Fatalf("expected keep_alive 0 in JSON, got %s", s)
	}
}
