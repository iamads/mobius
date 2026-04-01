package openrouter

import (
	"strings"
	"testing"

	"mobius/internal/chat"
	"mobius/internal/provider"
	"mobius/internal/tools"
)

func TestBuildRequestPayloadIncludesTools(t *testing.T) {
	payload := BuildRequestPayload(provider.Request{
		Model: "model",
		SystemMessages: []chat.Message{
			{Role: chat.RoleSystem, Content: "system"},
		},
		Messages: []chat.Message{
			{Role: chat.RoleUser, Content: "user"},
		},
		ToolDefinitions: []tools.Definition{
			{
				Name:        "bash",
				Description: "run shell",
				Schema: tools.Schema{
					Type: "object",
				},
			},
		},
	})

	if payload.Model != "model" {
		t.Fatalf("expected model, got %q", payload.Model)
	}
	if len(payload.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(payload.Messages))
	}
	if len(payload.Tools) != 1 || payload.Tools[0].Function.Name != "bash" {
		t.Fatalf("expected bash tool payload, got %#v", payload.Tools)
	}
}

func TestNormalizeResponseMapsToolCalls(t *testing.T) {
	body := []byte(`{"choices":[{"message":{"role":"assistant","tool_calls":[{"id":"call_1","type":"function","function":{"name":"bash","arguments":"{\"command\":\"pwd\"}"}}]}}]}`)
	response, err := NormalizeResponse(body)
	if err != nil {
		t.Fatalf("normalize response: %v", err)
	}
	if len(response.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(response.ToolCalls))
	}
	if response.ToolCalls[0].Arguments["command"] != "pwd" {
		t.Fatalf("unexpected arguments: %#v", response.ToolCalls[0].Arguments)
	}
}

func TestNormalizeResponseMapsAssistantMessage(t *testing.T) {
	body := []byte(`{"choices":[{"message":{"role":"assistant","content":"hello"}}]}`)
	response, err := NormalizeResponse(body)
	if err != nil {
		t.Fatalf("normalize response: %v", err)
	}
	if response.AssistantMessage == nil || !strings.Contains(response.AssistantMessage.Content, "hello") {
		t.Fatalf("unexpected assistant message: %#v", response.AssistantMessage)
	}
}
