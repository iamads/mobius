package engine

import (
	"context"
	"strings"
	"testing"

	"mobius/internal/chat"
	"mobius/internal/confirm"
	"mobius/internal/prompt"
	"mobius/internal/provider"
	"mobius/internal/tools"
)

type fakeProvider struct {
	responses []provider.Response
	requests  []provider.Request
}

func (f *fakeProvider) Complete(_ context.Context, request provider.Request) (provider.Response, error) {
	f.requests = append(f.requests, request)
	response := f.responses[0]
	f.responses = f.responses[1:]
	return response, nil
}

type fakeConfirmer struct {
	approve bool
}

func (f fakeConfirmer) Approve(confirm.Request) bool { return f.approve }

type fakeTool struct{}

func (fakeTool) Definition() tools.Definition {
	return tools.Definition{
		Name:        "bash",
		Description: "run commands",
		Schema: tools.Schema{
			Type: "object",
		},
	}
}

func (fakeTool) Execute(_ context.Context, call tools.Call) tools.Result {
	return tools.Result{
		CallID: call.ID,
		Name:   call.Name,
		Output: "executed",
	}
}

func TestProcessTurnDenialContinuesProviderLoop(t *testing.T) {
	session := chat.NewSession()
	providerClient := &fakeProvider{
		responses: []provider.Response{
			{
				ToolCalls: []tools.Call{
					{ID: "1", Name: "bash", Arguments: map[string]any{"command": "pwd"}},
				},
			},
			{
				AssistantMessage: &chat.Message{Role: chat.RoleAssistant, Content: "understood"},
			},
		},
	}

	engine := Engine{
		Model:          "model",
		ToolRetryLimit: 3,
		Session:        session,
		PromptBuilder:  prompt.Builder{},
		Provider:       providerClient,
		Registry:       tools.NewRegistry(fakeTool{}),
		Confirmer:      fakeConfirmer{approve: false},
	}

	message, err := engine.ProcessTurn(context.Background(), "hello")
	if err != nil {
		t.Fatalf("process turn: %v", err)
	}
	if message.Content != "understood" {
		t.Fatalf("unexpected assistant message: %#v", message)
	}

	messages := session.Messages()
	if len(messages) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(messages))
	}
	if messages[1].Role != chat.RoleTool || !strings.Contains(messages[1].Content, `"denied":true`) {
		t.Fatalf("expected denied tool result, got %#v", messages[1])
	}
	if len(providerClient.requests) != 2 {
		t.Fatalf("expected 2 provider requests, got %d", len(providerClient.requests))
	}
	if len(providerClient.requests[0].SystemMessages) != 1 {
		t.Fatalf("expected request-scoped system prompt")
	}
	if len(providerClient.requests[1].Messages) != 2 {
		t.Fatalf("expected second request to include user and tool message, got %d", len(providerClient.requests[1].Messages))
	}
}

func TestProcessTurnBlocksRepeatedToolCall(t *testing.T) {
	session := chat.NewSession()
	providerClient := &fakeProvider{
		responses: []provider.Response{
			{ToolCalls: []tools.Call{{ID: "1", Name: "bash", Arguments: map[string]any{"command": "pwd"}}}},
			{ToolCalls: []tools.Call{{ID: "2", Name: "bash", Arguments: map[string]any{"command": "pwd"}}}},
		},
	}

	engine := Engine{
		Model:          "model",
		ToolRetryLimit: 1,
		Session:        session,
		PromptBuilder:  prompt.Builder{},
		Provider:       providerClient,
		Registry:       tools.NewRegistry(fakeTool{}),
		Confirmer:      fakeConfirmer{approve: false},
	}

	if _, err := engine.ProcessTurn(context.Background(), "hello"); err == nil {
		t.Fatal("expected retry limit error")
	}
}
