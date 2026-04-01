package bash

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"

	"mobius/internal/tools"
)

type Tool struct{}

func New() Tool {
	return Tool{}
}

func (Tool) Definition() tools.Definition {
	return tools.Definition{
		Name:        "bash",
		Description: "Execute a bash command after explicit user approval.",
		Schema: tools.Schema{
			Type: "object",
			Properties: map[string]any{
				"command": map[string]any{
					"type":        "string",
					"description": "The shell command to execute.",
				},
			},
			Required: []string{"command"},
		},
	}
}

func (Tool) Execute(ctx context.Context, call tools.Call) tools.Result {
	commandValue, ok := call.Arguments["command"].(string)
	if !ok || commandValue == "" {
		return tools.Result{
			CallID: call.ID,
			Name:   call.Name,
			Err:    fmt.Errorf("command argument is required"),
		}
	}

	cmd := exec.CommandContext(ctx, "/bin/sh", "-lc", commandValue)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	output := stdout.String()
	if stderr.Len() > 0 {
		if output != "" {
			output += "\n"
		}
		output += stderr.String()
	}

	return tools.Result{
		CallID:   call.ID,
		Name:     call.Name,
		Output:   output,
		ExitCode: exitCode,
		Err:      err,
	}
}
