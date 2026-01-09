package llm

import (
	"context"
	"fmt"
	"os"
)

// Client is a unified LLM client that supports multiple providers
type Client struct {
	provider  string
	openai    *OpenAIClient
	anthropic *AnthropicClient
}

// NewClient creates a new LLM client based on the provider
func NewClient(provider string) (*Client, error) {
	client := &Client{provider: provider}

	switch provider {
	case "openai":
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY environment variable is required")
		}
		client.openai = NewOpenAIClient(apiKey)

	case "anthropic":
		apiKey := os.Getenv("ANTHROPIC_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("ANTHROPIC_API_KEY environment variable is required")
		}
		client.anthropic = NewAnthropicClient(apiKey)

	default:
		return nil, fmt.Errorf("unsupported provider: %s (must be 'openai' or 'anthropic')", provider)
	}

	return client, nil
}

// Chat sends a chat completion request to the configured provider
func (c *Client) Chat(ctx context.Context, messages []Message) (string, error) {
	return c.ChatWithOptions(ctx, messages, 0.7, 0)
}

// ChatWithOptions sends a chat completion request with custom options
func (c *Client) ChatWithOptions(ctx context.Context, messages []Message, temperature float64, maxTokens int) (string, error) {
	switch c.provider {
	case "openai":
		return c.openai.Chat(ctx, messages, temperature, maxTokens)
	case "anthropic":
		return c.anthropic.Chat(ctx, messages, temperature, maxTokens)
	default:
		return "", fmt.Errorf("unsupported provider: %s", c.provider)
	}
}

// Provider returns the current provider name
func (c *Client) Provider() string {
	return c.provider
}
