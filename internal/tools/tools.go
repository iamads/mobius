package tools

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
)

type Schema struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties,omitempty"`
	Required   []string       `json:"required,omitempty"`
}

type Definition struct {
	Name        string
	Description string
	Schema      Schema
}

type Call struct {
	ID        string
	Name      string
	Arguments map[string]any
}

type Result struct {
	CallID   string
	Name     string
	Output   string
	ExitCode int
	Denied   bool
	Err      error
}

type Tool interface {
	Definition() Definition
	Execute(context.Context, Call) Result
}

type Registry struct {
	tools map[string]Tool
}

func NewRegistry(toolList ...Tool) *Registry {
	registry := &Registry{tools: make(map[string]Tool, len(toolList))}
	for _, tool := range toolList {
		registry.Register(tool)
	}
	return registry
}

func (r *Registry) Register(tool Tool) {
	r.tools[tool.Definition().Name] = tool
}

func (r *Registry) Lookup(name string) (Tool, error) {
	tool, ok := r.tools[name]
	if !ok {
		return nil, errors.New("unknown tool: " + name)
	}
	return tool, nil
}

func (r *Registry) Definitions() []Definition {
	definitions := make([]Definition, 0, len(r.tools))
	for _, tool := range r.tools {
		definitions = append(definitions, tool.Definition())
	}

	sort.Slice(definitions, func(i, j int) bool {
		return definitions[i].Name < definitions[j].Name
	})
	return definitions
}

func RetryKey(call Call) string {
	keys := make([]string, 0, len(call.Arguments))
	for key := range call.Arguments {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	normalized := make(map[string]any, len(keys))
	for _, key := range keys {
		normalized[key] = call.Arguments[key]
	}

	payload, _ := json.Marshal(normalized)
	return call.Name + ":" + string(payload)
}

func DeniedResult(call Call) Result {
	return Result{
		CallID: call.ID,
		Name:   call.Name,
		Output: "tool execution denied by user",
		Denied: true,
	}
}
