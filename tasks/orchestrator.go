package tasks

import (
	"context"
	"fmt"

	"github.com/braintrustdata/multiturn-go-rag-demo/llm"
	"github.com/braintrustdata/multiturn-go-rag-demo/routing"
	"github.com/braintrustdata/multiturn-go-rag-demo/tools"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

// Orchestrator coordinates the pipeline for each turn
type Orchestrator struct {
	llmClient     *llm.Client
	routingAgent  *routing.Agent
	toolRegistry  *tools.Registry
	scorer        *Scorer
}

// NewOrchestrator creates a new task orchestrator
func NewOrchestrator(
	llmClient *llm.Client,
	routingAgent *routing.Agent,
	toolRegistry *tools.Registry,
) *Orchestrator {
	return &Orchestrator{
		llmClient:    llmClient,
		routingAgent: routingAgent,
		toolRegistry: toolRegistry,
		scorer:       NewScorer(),
	}
}

// ProcessTurn processes a single conversation turn
func (o *Orchestrator) ProcessTurn(ctx context.Context, userQuery string, history []llm.Message) (*TurnResult, error) {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, "pipeline")
	defer span.End()

	_ = tools.SetJSONAttr(span, "braintrust.span_attributes", map[string]string{"type": "task"})
	_ = tools.SetJSONAttr(span, "braintrust.input_json", map[string]any{"user_query": userQuery})

	result := &TurnResult{}

	// Step 1: Routing - decide which tool to use
	toolDescriptions := o.toolRegistry.List()
	toolName, err := o.routingAgent.SelectTool(ctx, userQuery, toolDescriptions)
	if err != nil {
		return nil, fmt.Errorf("routing failed: %w", err)
	}

	span.SetAttributes(attribute.String("routing.selected_tool", toolName))

	// Step 2: Tool execution (if needed)
	var toolOutput map[string]any
	if toolName != "none" {
		toolOutput, err = o.executeTool(ctx, toolName, userQuery)
		if err != nil {
			span.SetAttributes(attribute.String("tool.error", err.Error()))
			// Continue with error in tool output
			toolOutput = map[string]any{"error": err.Error()}
		}

		result.ToolUsed = toolName
		result.ToolResult = toolOutput

		// Step 3: Score tool execution
		if err == nil {
			input := map[string]any{"query": userQuery}
			score := o.scorer.ScoreTool(ctx, toolName, input, toolOutput)
			result.ToolScore = score
		}
	}

	// Step 4: Generate LLM response
	llmResponse, err := o.generateResponse(ctx, userQuery, toolName, toolOutput, history)
	if err != nil {
		return nil, fmt.Errorf("LLM response generation failed: %w", err)
	}

	result.LLMResponse = llmResponse

	_ = tools.SetJSONAttr(span, "braintrust.output_json", map[string]any{"llm_response": llmResponse})

	return result, nil
}

// executeTool runs the specified tool
func (o *Orchestrator) executeTool(ctx context.Context, toolName, query string) (map[string]any, error) {
	// Prepare tool input based on tool type
	input := make(map[string]any)

	switch toolName {
	case "ride_estimate":
		// Extract ride details from query
		pickup, destination := extractLocations(query)
		input["pickup"] = pickup
		input["destination"] = destination
		input["ride_type"] = "standard" // Default, can be enhanced with query parsing
	case "trip_history":
		// For trip history, we need a phone number (mock for demo)
		input["user_phone"] = "+34612345678" // Using the demo phone number
		input["limit"] = 5
	case "knowledge_base":
		input["query"] = query
	default:
		input["query"] = query
	}

	return o.toolRegistry.Execute(ctx, toolName, input)
}

// generateResponse creates the final LLM response
func (o *Orchestrator) generateResponse(
	ctx context.Context,
	userQuery string,
	toolName string,
	toolResult map[string]any,
	history []llm.Message,
) (string, error) {
	// Build messages for LLM
	messages := make([]llm.Message, len(history))
	copy(messages, history)

	// If a tool was used, add its result to the context
	if toolName != "none" && toolResult != nil {
		toolContext := fmt.Sprintf("\n\n[Tool '%s' returned: %v]", toolName, formatToolResult(toolResult))
		// Append tool context to the last user message
		if len(messages) > 0 {
			lastMsg := &messages[len(messages)-1]
			lastMsg.Content += toolContext
		}
	}

	// Generate response
	response, err := o.llmClient.Chat(ctx, messages)
	if err != nil {
		return "", err
	}

	return response, nil
}

// Helper functions

func extractLocations(query string) (pickup, destination string) {
	// Simple heuristic: look for "from X to Y" pattern
	query = toLower(query)

	// Madrid locations for Cabify demo
	madrLocation := []string{"gran via", "barajas", "airport", "sol", "atocha", "retiro", "salamanca"}

	var found []string
	for _, loc := range madrLocation {
		if contains(query, loc) {
			found = append(found, loc)
		}
	}

	// If we found 2+ locations, use first two as pickup and destination
	if len(found) >= 2 {
		return found[0], found[1]
	} else if len(found) == 1 {
		return found[0], "city center"
	}

	// Default fallback
	return "current location", "destination"
}

func formatToolResult(result map[string]any) string {
	// Format tool result for LLM context
	if result == nil {
		return "no result"
	}

	// Simple formatting
	output := ""
	for key, value := range result {
		output += fmt.Sprintf("%s: %v, ", key, value)
	}
	return output
}

func containsCaseInsensitive(s, substr string) bool {
	s = toLower(s)
	substr = toLower(substr)
	return contains(s, substr)
}

func toLower(s string) string {
	// Simple lowercase conversion
	result := ""
	for _, c := range s {
		if c >= 'A' && c <= 'Z' {
			result += string(c + 32)
		} else {
			result += string(c)
		}
	}
	return result
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
