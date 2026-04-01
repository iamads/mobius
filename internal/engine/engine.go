package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"mobius/internal/chat"
	"mobius/internal/confirm"
	"mobius/internal/prompt"
	"mobius/internal/provider"
	"mobius/internal/tools"
)

type Engine struct {
	Model          string
	ToolRetryLimit int
	Session        *chat.Session
	PromptBuilder  prompt.Builder
	Provider       provider.Client
	Registry       *tools.Registry
	Confirmer      confirm.Resolver
}

func (e *Engine) ProcessTurn(ctx context.Context, content string) (chat.Message, error) {
	if e.Session == nil || e.Provider == nil || e.Registry == nil || e.Confirmer == nil {
		return chat.Message{}, errors.New("engine dependencies are incomplete")
	}

	userMessage := chat.Message{Role: chat.RoleUser, Content: content}
	e.Session.Append(userMessage)

	attempts := make(map[string]int)
	for {
		systemMessage, err := e.PromptBuilder.Build(e.Registry)
		if err != nil {
			return chat.Message{}, err
		}

		response, err := e.Provider.Complete(ctx, provider.Request{
			Model:           e.Model,
			SystemMessages:  []chat.Message{systemMessage},
			Messages:        e.Session.Messages(),
			ToolDefinitions: e.Registry.Definitions(),
		})
		if err != nil {
			return chat.Message{}, err
		}

		if response.AssistantMessage != nil {
			e.Session.Append(*response.AssistantMessage)
			return *response.AssistantMessage, nil
		}

		if len(response.ToolCalls) == 0 {
			return chat.Message{}, errors.New("provider returned neither assistant message nor tool calls")
		}

		for _, call := range response.ToolCalls {
			key := tools.RetryKey(call)
			attempts[key]++
			if attempts[key] > e.ToolRetryLimit {
				return chat.Message{}, fmt.Errorf("tool retry limit exceeded for %s", call.Name)
			}

			var result tools.Result
			if !e.Confirmer.Approve(confirm.Request{ToolCall: call}) {
				result = tools.DeniedResult(call)
			} else {
				toolImpl, err := e.Registry.Lookup(call.Name)
				if err != nil {
					return chat.Message{}, err
				}
				result = toolImpl.Execute(ctx, call)
			}

			output, err := formatToolResult(result)
			if err != nil {
				return chat.Message{}, err
			}
			e.Session.Append(chat.Message{
				Role:       chat.RoleTool,
				Name:       result.Name,
				ToolCallID: result.CallID,
				Content:    output,
			})
		}
	}
}

func formatToolResult(result tools.Result) (string, error) {
	payload := map[string]any{
		"name":      result.Name,
		"output":    result.Output,
		"exit_code": result.ExitCode,
		"denied":    result.Denied,
	}
	if result.Err != nil {
		payload["error"] = result.Err.Error()
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
