package config

import "testing"

func TestValidateRequiresAPIKey(t *testing.T) {
	cfg := Config{Model: "test-model", ToolRetryLimit: DefaultToolRetryLimit}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected missing API key validation error")
	}
}

func TestValidateAcceptsDefaultRetryLimit(t *testing.T) {
	cfg := Config{
		OpenRouterAPIKey: "key",
		Model:            "test-model",
		ToolRetryLimit:   DefaultToolRetryLimit,
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected config to validate, got %v", err)
	}
}
