package provider

import (
	"context"

	"mobius/internal/chat"
	"mobius/internal/tools"
)

type Request struct {
	Model           string
	SystemMessages  []chat.Message
	Messages        []chat.Message
	ToolDefinitions []tools.Definition
}

type Response struct {
	AssistantMessage *chat.Message
	ToolCalls        []tools.Call
}

type Client interface {
	Complete(context.Context, Request) (Response, error)
}
