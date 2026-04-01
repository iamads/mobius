package openrouter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"mobius/internal/chat"
	"mobius/internal/provider"
	"mobius/internal/tools"
)

const defaultBaseURL = "https://openrouter.ai/api/v1/chat/completions"

type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		APIKey:     apiKey,
		BaseURL:    defaultBaseURL,
		HTTPClient: http.DefaultClient,
	}
}

type requestPayload struct {
	Model    string           `json:"model"`
	Messages []messagePayload `json:"messages"`
	Tools    []toolPayload    `json:"tools,omitempty"`
}

type messagePayload struct {
	Role       string `json:"role"`
	Content    string `json:"content"`
	Name       string `json:"name,omitempty"`
	ToolCallID string `json:"tool_call_id,omitempty"`
}

type toolPayload struct {
	Type     string              `json:"type"`
	Function toolFunctionPayload `json:"function"`
}

type toolFunctionPayload struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Parameters  tools.Schema `json:"parameters"`
}

type responsePayload struct {
	Choices []struct {
		Message struct {
			Role      string `json:"role"`
			Content   string `json:"content"`
			ToolCalls []struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
}

func BuildRequestPayload(request provider.Request) requestPayload {
	messages := make([]messagePayload, 0, len(request.SystemMessages)+len(request.Messages))
	for _, message := range append(append([]chat.Message{}, request.SystemMessages...), request.Messages...) {
		messages = append(messages, messagePayload{
			Role:       string(message.Role),
			Content:    message.Content,
			Name:       message.Name,
			ToolCallID: message.ToolCallID,
		})
	}

	payload := requestPayload{
		Model:    request.Model,
		Messages: messages,
	}

	if len(request.ToolDefinitions) > 0 {
		payload.Tools = make([]toolPayload, 0, len(request.ToolDefinitions))
		for _, definition := range request.ToolDefinitions {
			payload.Tools = append(payload.Tools, toolPayload{
				Type: "function",
				Function: toolFunctionPayload{
					Name:        definition.Name,
					Description: definition.Description,
					Parameters:  definition.Schema,
				},
			})
		}
	}

	return payload
}

func NormalizeResponse(body []byte) (provider.Response, error) {
	var payload responsePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return provider.Response{}, err
	}
	if len(payload.Choices) == 0 {
		return provider.Response{}, fmt.Errorf("openrouter returned no choices")
	}

	message := payload.Choices[0].Message
	if len(message.ToolCalls) > 0 {
		toolCalls := make([]tools.Call, 0, len(message.ToolCalls))
		for _, toolCall := range message.ToolCalls {
			arguments := make(map[string]any)
			if toolCall.Function.Arguments != "" {
				if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &arguments); err != nil {
					return provider.Response{}, err
				}
			}
			toolCalls = append(toolCalls, tools.Call{
				ID:        toolCall.ID,
				Name:      toolCall.Function.Name,
				Arguments: arguments,
			})
		}
		return provider.Response{ToolCalls: toolCalls}, nil
	}

	return provider.Response{
		AssistantMessage: &chat.Message{
			Role:    chat.RoleAssistant,
			Content: message.Content,
		},
	}, nil
}

func (c *Client) Complete(ctx context.Context, request provider.Request) (provider.Response, error) {
	payload := BuildRequestPayload(request)
	body, err := json.Marshal(payload)
	if err != nil {
		return provider.Response{}, err
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	baseURL := c.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL, bytes.NewReader(body))
	if err != nil {
		return provider.Response{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return provider.Response{}, err
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return provider.Response{}, err
	}
	if resp.StatusCode >= 400 {
		return provider.Response{}, fmt.Errorf("openrouter error: %s", string(responseBody))
	}

	return NormalizeResponse(responseBody)
}
