package tools

import "context"

// Tool represents a tool that can be executed
type Tool interface {
	// Name returns the tool name
	Name() string

	// Description returns a description of what the tool does
	Description() string

	// Execute runs the tool with the given input
	Execute(ctx context.Context, input map[string]any) (map[string]any, error)
}

// ToolResult represents the result of a tool execution
type ToolResult struct {
	ToolName string         `json:"tool_name"`
	Input    map[string]any `json:"input"`
	Output   map[string]any `json:"output"`
	Error    string         `json:"error,omitempty"`
}
