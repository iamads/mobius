package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestQuitOnCtrlC(t *testing.T) {
	model := New(nil)
	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("expected quit command")
	}
	if !updated.(Model).quitting {
		t.Fatal("expected model to quit")
	}
}
