package llm

import (
	"context"
	"fmt"

	"github.com/braintrustdata/braintrust-sdk-go/trace/contrib/openai"
	openaiSDK "github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

// OpenAIClient wraps the OpenAI client
type OpenAIClient struct {
	client openaiSDK.Client
	model  string
}

// NewOpenAIClient creates a new OpenAI client
func NewOpenAIClient(apiKey string) *OpenAIClient {
	return &OpenAIClient{
		client: openaiSDK.NewClient(
			option.WithAPIKey(apiKey),
			option.WithMiddleware(openai.NewMiddleware()),
		),
		model: "gpt-4o-mini",
	}
}

// Chat sends a chat completion request
func (c *OpenAIClient) Chat(ctx context.Context, messages []Message, temperature float64, maxTokens int) (string, error) {
	params := openaiSDK.ChatCompletionNewParams{
		Model:    openaiSDK.ChatModelGPT4oMini,
		Messages: ToOpenAIMessages(messages),
	}

	if temperature > 0 {
		params.Temperature = openaiSDK.Float(temperature)
	}

	if maxTokens > 0 {
		params.MaxCompletionTokens = openaiSDK.Int(int64(maxTokens))
	}

	resp, err := c.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return "", fmt.Errorf("OpenAI API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI")
	}

	return resp.Choices[0].Message.Content, nil
}
