package prompt

import (
	"os"
	"strings"

	"mobius/internal/chat"
	"mobius/internal/tools"
)

type Builder struct {
	AgentsPath string
}

func (b Builder) Build(registry *tools.Registry) (chat.Message, error) {
	parts := make([]string, 0, 2)

	if b.AgentsPath != "" {
		if data, err := os.ReadFile(b.AgentsPath); err == nil && len(data) > 0 {
			parts = append(parts, strings.TrimSpace(string(data)))
		}
	}

	definitions := registry.Definitions()
	if len(definitions) > 0 {
		toolLines := make([]string, 0, len(definitions))
		for _, definition := range definitions {
			toolLines = append(toolLines, definition.Name+": "+definition.Description)
		}
		parts = append(parts, "Available tools:\n"+strings.Join(toolLines, "\n"))
	}

	return chat.Message{
		Role:    chat.RoleSystem,
		Content: strings.TrimSpace(strings.Join(parts, "\n\n")),
	}, nil
}
