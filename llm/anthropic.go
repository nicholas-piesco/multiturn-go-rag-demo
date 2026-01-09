package llm

import (
	"context"
	"fmt"

	anthropicSDK "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	traceanthropic "github.com/braintrustdata/braintrust-sdk-go/trace/contrib/anthropic"
)

// AnthropicClient wraps the Anthropic client
type AnthropicClient struct {
	client anthropicSDK.Client
	model  string
}

// NewAnthropicClient creates a new Anthropic client
func NewAnthropicClient(apiKey string) *AnthropicClient {
	return &AnthropicClient{
		client: anthropicSDK.NewClient(
			option.WithAPIKey(apiKey),
			option.WithMiddleware(traceanthropic.NewMiddleware()),
		),
		model: "claude-sonnet-4-5-20250929",
	}
}

// Chat sends a message request
func (c *AnthropicClient) Chat(ctx context.Context, messages []Message, temperature float64, maxTokens int) (string, error) {
	systemPrompt, anthropicMessages := ToAnthropicMessages(messages)

	maxTok := int64(4096)
	if maxTokens > 0 {
		maxTok = int64(maxTokens)
	}

	params := anthropicSDK.MessageNewParams{
		Model:     anthropicSDK.ModelClaude3_7SonnetLatest,
		Messages:  anthropicMessages,
		MaxTokens: maxTok,
	}

	if systemPrompt != "" {
		params.System = []anthropicSDK.TextBlockParam{
			{Text: systemPrompt},
		}
	}

	if temperature > 0 {
		params.Temperature = anthropicSDK.Float(temperature)
	}

	resp, err := c.client.Messages.New(ctx, params)
	if err != nil {
		return "", fmt.Errorf("Anthropic API error: %w", err)
	}

	if len(resp.Content) == 0 {
		return "", fmt.Errorf("no response from Anthropic")
	}

	// Extract text from content blocks
	var text string
	for _, block := range resp.Content {
		text += block.Text
	}

	return text, nil
}
