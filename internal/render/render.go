package render

import (
	"fmt"
	"strings"

	"mobius/internal/chat"
	"mobius/internal/tools"
)

func Message(message chat.Message) string {
	switch message.Role {
	case chat.RoleAssistant:
		return "assistant> " + message.Content
	case chat.RoleUser:
		return "you> " + message.Content
	case chat.RoleTool:
		return fmt.Sprintf("tool[%s]> %s", message.Name, strings.TrimSpace(message.Content))
	default:
		return message.Content
	}
}

func ToolCall(call tools.Call) string {
	return fmt.Sprintf("Tool request: %s %v", call.Name, call.Arguments)
}
