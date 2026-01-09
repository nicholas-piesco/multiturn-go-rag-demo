package conversation

import (
	"github.com/braintrustdata/multiturn-go-rag-demo/llm"
)

// History manages conversation message history
type History struct {
	messages []llm.Message
}

// NewHistory creates a new conversation history
func NewHistory() *History {
	return &History{
		messages: make([]llm.Message, 0),
	}
}

// AddSystemMessage adds a system message
func (h *History) AddSystemMessage(content string) {
	h.messages = append(h.messages, llm.Message{
		Role:    "system",
		Content: content,
	})
}

// AddUserMessage adds a user message
func (h *History) AddUserMessage(content string) {
	h.messages = append(h.messages, llm.Message{
		Role:    "user",
		Content: content,
	})
}

// AddAssistantMessage adds an assistant message
func (h *History) AddAssistantMessage(content string) {
	h.messages = append(h.messages, llm.Message{
		Role:    "assistant",
		Content: content,
	})
}

// GetMessages returns all messages
func (h *History) GetMessages() []llm.Message {
	return h.messages
}

// Clear clears the message history
func (h *History) Clear() {
	h.messages = make([]llm.Message, 0)
}
