package schema

import (
	"encoding/json"
	"slices"
	"testing"
)

type sampleToolParams struct {
	Path   string `json:"path" schema:"required" description:"Target file path"`
	Limit  int    `json:"limit,omitempty" description:"Max lines to read"`
	Strict *bool  `json:"strict,omitempty" description:"Optional boolean pointer"`
	Secret string `json:"-"`
}

func TestGenerateFunctionSchema_OpenAIStrictMode(t *testing.T) {
	gen := NewGenerator()
	fnSchema := gen.GenerateFunctionSchema("read", "Read a file", &sampleToolParams{})

	fn, ok := fnSchema["function"].(map[string]any)
	if !ok {
		t.Fatalf("expected function object, got %T", fnSchema["function"])
	}
	if strict, _ := fn["strict"].(bool); !strict {
		t.Fatalf("expected strict=true, got %v", fn["strict"])
	}

	params, ok := fn["parameters"].(map[string]any)
	if !ok {
		t.Fatalf("expected parameters object, got %T", fn["parameters"])
	}
	if addProps, _ := params["additionalProperties"].(bool); addProps {
		t.Fatalf("expected additionalProperties=false, got %v", params["additionalProperties"])
	}

	required, ok := params["required"].([]string)
	if !ok {
		t.Fatalf("expected required to be []string, got %T", params["required"])
	}

	// OpenAI Strict Mode requires every property key to appear in required
	for _, wantKey := range []string{"path", "limit", "strict"} {
		if !slices.Contains(required, wantKey) {
			t.Errorf("required %v is missing property %q", required, wantKey)
		}
	}
	if slices.Contains(required, "Secret") {
		t.Errorf("ignored field Secret must not be in required: %v", required)
	}

	props := params["properties"].(map[string]any)

	// Required field stays a single type
	pathProp := props["path"].(map[string]any)
	if pathProp["type"] != "string" {
		t.Errorf("expected path type 'string', got %v", pathProp["type"])
	}

	// Optional fields allow null in Strict Mode
	limitProp := props["limit"].(map[string]any)
	if got, ok := limitProp["type"].([]string); !ok || !slices.Equal(got, []string{"integer", "null"}) {
		t.Errorf("expected limit type [integer null], got %v", limitProp["type"])
	}

	strictProp := props["strict"].(map[string]any)
	if got, ok := strictProp["type"].([]string); !ok || !slices.Equal(got, []string{"boolean", "null"}) {
		t.Errorf("expected strict type [boolean null], got %v", strictProp["type"])
	}
}

func TestGenerateFunctionSchema_UnmarshalNullableOptionalParams(t *testing.T) {
	raw := []byte(`{"path":"main.go","limit":null,"strict":null}`)

	var got sampleToolParams
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("failed to unmarshal nullable optional fields: %v", err)
	}
	if got.Path != "main.go" || got.Limit != 0 || got.Strict != nil {
		t.Fatalf("unexpected unmarshaled struct: %+v", got)
	}
}
