package pipeline

import (
	"encoding/json"
	"testing"
)

func TestOllamaNewGeneratePayload_qwen3IncludesThinkOptionsFormat(t *testing.T) {
	t.Parallel()
	inf := ollamaInferenceOptions("qwen3:8b", ollamaCallOpts{})
	p := ollamaNewGeneratePayload("qwen3:8b", "sys", "user", any("0s"), true, ollamaStage1JSONSchema, inf)
	if p["think"] != false {
		t.Fatalf("expected think=false for qwen3:8b, got %#v", p["think"])
	}
	opts, ok := p["options"].(map[string]any)
	if !ok {
		t.Fatalf("expected options map, got %T", p["options"])
	}
	if opts["temperature"] != 0.35 || opts["top_p"] != 0.82 || opts["repeat_penalty"] != 1.1 {
		t.Fatalf("unexpected options: %#v", opts)
	}
	switch v := opts["num_ctx"].(type) {
	case int:
		if v != 8192 {
			t.Fatalf("num_ctx want 8192, got %d", v)
		}
	case float64:
		if int(v) != 8192 {
			t.Fatalf("num_ctx want 8192, got %v", v)
		}
	default:
		t.Fatalf("unexpected num_ctx type %T val %#v", v, v)
	}
	if p["keep_alive"] != "0s" {
		t.Fatalf("expected keep_alive 0s, got %#v", p["keep_alive"])
	}
	if _, has := p["format"]; !has {
		t.Fatal("expected format field")
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(raw) {
		t.Fatal("payload must marshal to valid JSON")
	}
}

func TestOllamaNewGeneratePayload_nonQwen3OmitsThink(t *testing.T) {
	t.Parallel()
	p := ollamaNewGeneratePayload("llama3.2:3b", "s", "u", nil, true, "json", ollamaInferenceOptions("llama3.2:3b", ollamaCallOpts{}))
	if _, has := p["think"]; has {
		t.Fatalf("did not expect think for non-qwen3 model, payload=%#v", p)
	}
}

func TestOllamaInferenceOptions_stage1SmallTighter(t *testing.T) {
	t.Parallel()
	o := ollamaInferenceOptions("qwen3:8b", ollamaCallOpts{QwenStage1Small: true})
	if o["temperature"] != 0.3 || o["top_p"] != 0.8 {
		t.Fatalf("expected tighter sampling for stage1-small, got %#v", o)
	}
}

func TestOllamaInferenceOptions_stage1InferenceTight(t *testing.T) {
	t.Parallel()
	o := ollamaInferenceOptions("qwen3:8b", ollamaCallOpts{Stage1InferenceTight: true})
	if o["temperature"] != 0.2 || o["top_p"] != 0.8 || o["repeat_penalty"] != 1.1 {
		t.Fatalf("expected stage1 tight sampling, got %#v", o)
	}
}

func TestOllamaInferenceOptions_stage2CompactPlan(t *testing.T) {
	t.Parallel()
	o := ollamaInferenceOptions("qwen3:8b", ollamaCallOpts{Stage2CompactPlan: true})
	if o["temperature"] != 0.32 || o["top_p"] != 0.85 {
		t.Fatalf("expected stage2 compact plan sampling, got %#v", o)
	}
	np, ok := o["num_predict"]
	if !ok {
		t.Fatal("expected num_predict for stage2 compact plan")
	}
	switch v := np.(type) {
	case int:
		if v != 720 {
			t.Fatalf("num_predict want 720, got %d", v)
		}
	case float64:
		if int(v) != 720 {
			t.Fatalf("num_predict want 720, got %v", v)
		}
	default:
		t.Fatalf("unexpected num_predict type %T", np)
	}
}

func TestOllamaInferenceOptions_stage2Narrative(t *testing.T) {
	t.Parallel()
	o := ollamaInferenceOptions("qwen3:8b", ollamaCallOpts{Stage2Narrative: true})
	if o["temperature"] != 0.38 || o["top_p"] != 0.85 {
		t.Fatalf("expected stage2 narrative sampling, got %#v", o)
	}
}

func TestOllamaInferenceOptions_stage3Narrative(t *testing.T) {
	t.Parallel()
	o := ollamaInferenceOptions("qwen3:8b", ollamaCallOpts{Stage3Narrative: true})
	if o["temperature"] != 0.52 || o["top_p"] != 0.88 {
		t.Fatalf("expected stage3 narrative sampling, got %#v", o)
	}
}

func TestOllamaNewGeneratePayload_qwen3OmitsThinkWhenAPINotThinkFalse(t *testing.T) {
	t.Parallel()
	inf := ollamaInferenceOptions("qwen3:8b", ollamaCallOpts{})
	p := ollamaNewGeneratePayload("qwen3:8b", "sys", "user", any("0s"), false, "json", inf)
	if _, has := p["think"]; has {
		t.Fatalf("expected no think field when think API flag is false, got %#v", p["think"])
	}
}
