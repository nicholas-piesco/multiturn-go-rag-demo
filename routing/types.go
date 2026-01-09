package routing

// RoutingDecision represents a tool routing decision
type RoutingDecision struct {
	ToolName   string  `json:"tool_name"`   // Name of the tool to use (or "none")
	Confidence float64 `json:"confidence"`  // Confidence in the decision (0-1)
	Reasoning  string  `json:"reasoning"`   // Explanation of the decision
}
