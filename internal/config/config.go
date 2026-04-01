package config

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
)

const DefaultToolRetryLimit = 3

type Config struct {
	OpenRouterAPIKey string
	Model            string
	ToolRetryLimit   int
	RepoRoot         string
	AgentsPath       string
}

func Load() (Config, error) {
	repoRoot, err := os.Getwd()
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		OpenRouterAPIKey: os.Getenv("OPENROUTER_API_KEY"),
		Model:            getenvDefault("OPENROUTER_MODEL", "openai/gpt-4.1-mini"),
		ToolRetryLimit:   DefaultToolRetryLimit,
		RepoRoot:         repoRoot,
		AgentsPath:       filepath.Join(repoRoot, "AGENTS.md"),
	}

	if raw := os.Getenv("TOOL_RETRY_LIMIT"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, err
		}
		cfg.ToolRetryLimit = value
	}

	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if c.OpenRouterAPIKey == "" {
		return errors.New("OPENROUTER_API_KEY is required")
	}
	if c.Model == "" {
		return errors.New("model is required")
	}
	if c.ToolRetryLimit <= 0 {
		return errors.New("tool retry limit must be positive")
	}
	return nil
}

func getenvDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
