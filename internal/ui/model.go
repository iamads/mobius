package ui

import (
	"context"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"mobius/internal/engine"
	"mobius/internal/render"
)

type Model struct {
	engine   *engine.Engine
	lines    []string
	input    string
	quitting bool
	err      string
}

func New(engine *engine.Engine) Model {
	return Model{
		engine: engine,
		lines:  make([]string, 0),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			m.quitting = true
			return m, tea.Quit
		case tea.KeyEnter:
			trimmed := strings.TrimSpace(m.input)
			if trimmed == "" {
				return m, nil
			}
			if trimmed == "quit" || trimmed == "exit" {
				m.quitting = true
				return m, tea.Quit
			}
			m.lines = append(m.lines, "you> "+trimmed)
			if m.engine != nil {
				message, err := m.engine.ProcessTurn(context.Background(), trimmed)
				if err != nil {
					m.err = err.Error()
				} else {
					m.lines = append(m.lines, render.Message(message))
					m.err = ""
				}
			}
			m.input = ""
			return m, nil
		case tea.KeyBackspace:
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
			return m, nil
		default:
			if msg.Type == tea.KeyRunes {
				m.input += string(msg.Runes)
			}
			return m, nil
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return "bye\n"
	}

	var builder strings.Builder
	for _, line := range m.lines {
		builder.WriteString(line)
		builder.WriteByte('\n')
	}
	if m.err != "" {
		builder.WriteString("error: ")
		builder.WriteString(m.err)
		builder.WriteByte('\n')
	}
	builder.WriteString("> ")
	builder.WriteString(m.input)
	return builder.String()
}
