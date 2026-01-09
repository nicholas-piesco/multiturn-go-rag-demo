package tasks

// Score represents a quality score for a tool execution
type Score struct {
	Completeness float64 `json:"completeness"` // 0.0-1.0
	Validity     float64 `json:"validity"`     // 0.0-1.0
	Overall      float64 `json:"overall"`      // 0.0-1.0
	Rationale    string  `json:"rationale"`    // Explanation
}

// TurnResult represents the result of processing a turn
type TurnResult struct{
	ToolUsed    string         `json:"tool_used"`
	ToolResult  map[string]any `json:"tool_result,omitempty"`
	ToolScore   *Score         `json:"tool_score,omitempty"`
	LLMResponse string         `json:"llm_response"`
}
