package main

import (
	"bufio"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"mobius/internal/chat"
	"mobius/internal/config"
	"mobius/internal/confirm"
	"mobius/internal/engine"
	"mobius/internal/prompt"
	"mobius/internal/provider/openrouter"
	"mobius/internal/tools"
	bashtool "mobius/internal/tools/bash"
	"mobius/internal/ui"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	registry := tools.NewRegistry(bashtool.New())
	session := chat.NewSession()
	promptBuilder := prompt.Builder{AgentsPath: cfg.AgentsPath}
	providerClient := openrouter.New(cfg.OpenRouterAPIKey)
	confirmer := confirm.PromptResolver{
		Reader: bufio.NewReader(os.Stdin),
		Writer: os.Stdout,
	}
	engineInstance := &engine.Engine{
		Model:          cfg.Model,
		ToolRetryLimit: cfg.ToolRetryLimit,
		Session:        session,
		PromptBuilder:  promptBuilder,
		Provider:       providerClient,
		Registry:       registry,
		Confirmer:      confirmer,
	}

	program := tea.NewProgram(ui.New(engineInstance))
	if _, err := program.Run(); err != nil {
		log.Fatal(err)
	}
}
