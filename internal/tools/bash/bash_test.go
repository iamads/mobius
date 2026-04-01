package bash

import (
	"context"
	"testing"

	"mobius/internal/tools"
)

func TestBashExecuteSuccess(t *testing.T) {
	result := New().Execute(context.Background(), tools.Call{
		ID:   "1",
		Name: "bash",
		Arguments: map[string]any{
			"command": "printf 'hello'",
		},
	})

	if result.Err != nil {
		t.Fatalf("expected success, got %v", result.Err)
	}
	if result.Output != "hello" {
		t.Fatalf("expected hello, got %q", result.Output)
	}
}

func TestBashExecuteFailure(t *testing.T) {
	result := New().Execute(context.Background(), tools.Call{
		ID:   "2",
		Name: "bash",
		Arguments: map[string]any{
			"command": "echo boom 1>&2; exit 7",
		},
	})

	if result.ExitCode != 7 {
		t.Fatalf("expected exit code 7, got %d", result.ExitCode)
	}
	if result.Output == "" {
		t.Fatal("expected stderr in output")
	}
}
