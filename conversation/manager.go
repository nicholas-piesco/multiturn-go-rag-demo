package conversation

import (
	"context"
	"fmt"

	"github.com/braintrustdata/multiturn-go-rag-demo/llm"
	"github.com/braintrustdata/multiturn-go-rag-demo/tools"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Manager manages conversations with proper span tracking
type Manager struct {
	conversation     *Conversation
	history          *History
	conversationSpan trace.Span
	currentTurnNum   int
}

// NewManager creates a new conversation manager
func NewManager(conversationID string) *Manager {
	return &Manager{
		conversation: &Conversation{
			ID:       conversationID,
			Messages: make([]llm.Message, 0),
			Turns:    make([]Turn, 0),
			Metadata: make(map[string]any),
		},
		history:        NewHistory(),
		currentTurnNum: 0,
	}
}

// StartConversation creates the root conversation span
func (m *Manager) StartConversation(ctx context.Context) (context.Context, error) {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, "conversation")
	m.conversationSpan = span

	// Set span type
	_ = tools.SetJSONAttr(span, "braintrust.span_attributes", map[string]string{"type": "task"})

	span.SetAttributes(
		attribute.String("conversation.id", m.conversation.ID),
	)

	// Set initial input
	_ = tools.SetJSONAttr(span, "braintrust.input_json", map[string]any{
		"conversation_id": m.conversation.ID,
		"channel":         "whatsapp",
	})

	return ctx, nil
}

// StartTurn creates a span for a conversation turn
func (m *Manager) StartTurn(ctx context.Context, userQuery string) (context.Context, trace.Span) {
	m.currentTurnNum++

	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, fmt.Sprintf("conversation_turn_%d", m.currentTurnNum))

	// Set span type
	_ = tools.SetJSONAttr(span, "braintrust.span_attributes", map[string]string{"type": "task"})

	span.SetAttributes(
		attribute.Int("turn.number", m.currentTurnNum),
		attribute.String("turn.user_query", userQuery),
	)

	// Set input for this turn
	_ = tools.SetJSONAttr(span, "braintrust.input_json", map[string]any{
		"turn_number": m.currentTurnNum,
		"user_query":  userQuery,
	})

	// Add user message to history
	m.history.AddUserMessage(userQuery)

	return ctx, span
}

// EndTurn completes a conversation turn
func (m *Manager) EndTurn(span trace.Span, toolUsed string, toolResult map[string]any, llmResponse string) {
	// Add assistant response to history
	m.history.AddAssistantMessage(llmResponse)

	// Record turn in conversation
	turn := Turn{
		TurnNumber:  m.currentTurnNum,
		UserQuery:   m.history.GetMessages()[len(m.history.GetMessages())-2].Content,
		ToolUsed:    toolUsed,
		ToolResult:  toolResult,
		LLMResponse: llmResponse,
	}
	m.conversation.Turns = append(m.conversation.Turns, turn)

	// Set output for this turn
	_ = tools.SetJSONAttr(span, "braintrust.output_json", map[string]any{
		"tool_used":    toolUsed,
		"tool_result":  toolResult,
		"llm_response": llmResponse,
	})

	// Update span attributes
	span.SetAttributes(
		attribute.String("turn.tool_used", toolUsed),
	)

	span.End()
}

// EndConversation completes the conversation
func (m *Manager) EndConversation() {
	m.conversationSpan.SetAttributes(
		attribute.Int("conversation.total_turns", m.currentTurnNum),
	)

	// Set final conversation output
	_ = tools.SetJSONAttr(m.conversationSpan, "braintrust.output_json", map[string]any{
		"conversation_id": m.conversation.ID,
		"total_turns":     m.currentTurnNum,
		"turns":           m.conversation.Turns,
	})

	m.conversationSpan.End()
}

// GetHistory returns the conversation history
func (m *Manager) GetHistory() *History {
	return m.history
}

// GetConversation returns the conversation data
func (m *Manager) GetConversation() *Conversation {
	return m.conversation
}

// GetConversationSpan returns the conversation span for permalink generation
func (m *Manager) GetConversationSpan() trace.Span {
	return m.conversationSpan
}
