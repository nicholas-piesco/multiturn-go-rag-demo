package tools

import (
	"context"
	"fmt"
)

// Registry manages available tools
type Registry struct {
	tools map[string]Tool
}

// NewRegistry creates a new tool registry
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register adds a tool to the registry
func (r *Registry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

// Get retrieves a tool by name
func (r *Registry) Get(name string) (Tool, error) {
	tool, ok := r.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool not found: %s", name)
	}
	return tool, nil
}

// List returns all available tool names and descriptions
func (r *Registry) List() map[string]string {
	descriptions := make(map[string]string)
	for name, tool := range r.tools {
		descriptions[name] = tool.Description()
	}
	return descriptions
}

// Execute runs a tool by name
func (r *Registry) Execute(ctx context.Context, name string, input map[string]any) (map[string]any, error) {
	tool, err := r.Get(name)
	if err != nil {
		return nil, err
	}
	return tool.Execute(ctx, input)
}
