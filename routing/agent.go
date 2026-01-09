package routing

import (
	"context"
	"fmt"

	"github.com/braintrustdata/multiturn-go-rag-demo/llm"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

// Agent makes routing decisions using an LLM
type Agent struct {
	llmClient *llm.Client
}

// NewAgent creates a new routing agent
func NewAgent(llmClient *llm.Client) *Agent {
	return &Agent{
		llmClient: llmClient,
	}
}

// SelectTool uses the LLM to decide which tool to use for a query
func (a *Agent) SelectTool(ctx context.Context, query string, toolDescriptions map[string]string) (string, error) {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, "routing.select_tool")
	defer span.End()

	span.SetAttributes(
		attribute.String("input.query", query),
		attribute.Int("available_tools", len(toolDescriptions)),
	)

	// Build routing prompt
	prompt := BuildRoutingPrompt(query, toolDescriptions)

	// Call LLM for routing decision
	messages := []llm.Message{
		{Role: "user", Content: prompt},
	}

	response, err := a.llmClient.ChatWithOptions(ctx, messages, 0.3, 50) // Low temperature for deterministic routing
	if err != nil {
		return "", fmt.Errorf("failed to get routing decision: %w", err)
	}

	// Parse tool name from response
	toolName := ParseToolName(response)

	span.SetAttributes(
		attribute.String("output.tool", toolName),
		attribute.String("output.raw_response", response),
	)

	// Validate tool name
	if toolName != "none" {
		if _, ok := toolDescriptions[toolName]; !ok {
			// Tool not found, return "none"
			span.SetAttributes(attribute.Bool("tool_not_found", true))
			return "none", nil
		}
	}

	return toolName, nil
}
