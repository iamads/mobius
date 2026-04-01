package prompt

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mobius/internal/tools"
)

type testTool struct {
	def tools.Definition
}

func (t testTool) Definition() tools.Definition { return t.def }
func (t testTool) Execute(_ context.Context, call tools.Call) tools.Result {
	return tools.Result{Name: call.Name}
}

func TestBuildIncludesAgentsAndTools(t *testing.T) {
	dir := t.TempDir()
	agentsPath := filepath.Join(dir, "AGENTS.md")
	if err := os.WriteFile(agentsPath, []byte("agent guidance"), 0o644); err != nil {
		t.Fatalf("write agents: %v", err)
	}

	builder := Builder{AgentsPath: agentsPath}
	registry := tools.NewRegistry(testTool{def: tools.Definition{Name: "bash", Description: "run commands"}})

	message, err := builder.Build(registry)
	if err != nil {
		t.Fatalf("build prompt: %v", err)
	}

	if !strings.Contains(message.Content, "agent guidance") {
		t.Fatalf("expected AGENTS content, got %q", message.Content)
	}
	if !strings.Contains(message.Content, "bash: run commands") {
		t.Fatalf("expected tool description, got %q", message.Content)
	}
}
