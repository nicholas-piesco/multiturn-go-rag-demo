package conversation

import (
	"github.com/braintrustdata/multiturn-go-rag-demo/llm"
)

// Conversation represents a multi-turn conversation
type Conversation struct {
	ID       string          `json:"id"`
	Messages []llm.Message   `json:"messages"`
	Turns    []Turn          `json:"turns"`
	Metadata map[string]any  `json:"metadata,omitempty"`
}

// Turn represents a single turn in the conversation
type Turn struct {
	TurnNumber  int            `json:"turn_number"`
	UserQuery   string         `json:"user_query"`
	ToolUsed    string         `json:"tool_used,omitempty"`
	ToolResult  map[string]any `json:"tool_result,omitempty"`
	LLMResponse string         `json:"llm_response"`
}
