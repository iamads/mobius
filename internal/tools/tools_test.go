package tools

import (
	"context"
	"testing"
)

type stubTool struct {
	def Definition
}

func (s stubTool) Definition() Definition { return s.def }
func (s stubTool) Execute(_ context.Context, call Call) Result {
	return Result{Name: call.Name}
}

func TestRegistryLookupAndDefinitions(t *testing.T) {
	registry := NewRegistry(
		stubTool{def: Definition{Name: "beta", Description: "b"}},
		stubTool{def: Definition{Name: "alpha", Description: "a"}},
	)

	if _, err := registry.Lookup("alpha"); err != nil {
		t.Fatalf("expected alpha to exist: %v", err)
	}

	definitions := registry.Definitions()
	if len(definitions) != 2 {
		t.Fatalf("expected 2 definitions, got %d", len(definitions))
	}
	if definitions[0].Name != "alpha" || definitions[1].Name != "beta" {
		t.Fatalf("expected sorted definitions, got %#v", definitions)
	}
}

func TestRetryKeyNormalizesArguments(t *testing.T) {
	first := RetryKey(Call{
		Name:      "bash",
		Arguments: map[string]any{"b": "2", "a": "1"},
	})
	second := RetryKey(Call{
		Name:      "bash",
		Arguments: map[string]any{"a": "1", "b": "2"},
	})

	if first != second {
		t.Fatalf("expected retry keys to match, got %q and %q", first, second)
	}
}
