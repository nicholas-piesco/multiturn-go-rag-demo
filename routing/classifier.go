package routing

import (
	"fmt"
	"strings"
)

// BuildRoutingPrompt creates a prompt for the LLM to decide which tool to use
func BuildRoutingPrompt(query string, toolDescriptions map[string]string) string {
	var toolList strings.Builder
	for name, desc := range toolDescriptions {
		toolList.WriteString(fmt.Sprintf("- %s: %s\n", name, desc))
	}

	return fmt.Sprintf(`You are a routing agent. Analyze the user's query and decide which tool to use.

Available tools:
%s

User query: "%s"

Respond with ONLY the tool name (one of: %s) if a tool is needed.
If no tool is needed, respond with "none".

Your response must be a single word - just the tool name or "none".`,
		toolList.String(),
		query,
		strings.Join(getToolNames(toolDescriptions), ", "))
}

// ParseToolName extracts the tool name from the LLM response
func ParseToolName(response string) string {
	// Clean and normalize the response
	toolName := strings.TrimSpace(strings.ToLower(response))

	// Remove common prefixes/suffixes
	toolName = strings.TrimPrefix(toolName, "tool:")
	toolName = strings.TrimPrefix(toolName, "use ")
	toolName = strings.TrimSuffix(toolName, ".")

	// Remove quotes
	toolName = strings.Trim(toolName, "\"'")

	return toolName
}

// getToolNames extracts tool names from the descriptions map
func getToolNames(toolDescriptions map[string]string) []string {
	names := make([]string, 0, len(toolDescriptions))
	for name := range toolDescriptions {
		names = append(names, name)
	}
	return names
}
