package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/braintrustdata/braintrust-sdk-go"
	"github.com/braintrustdata/multiturn-go-rag-demo/conversation"
	"github.com/braintrustdata/multiturn-go-rag-demo/llm"
	"github.com/braintrustdata/multiturn-go-rag-demo/rag"
	"github.com/braintrustdata/multiturn-go-rag-demo/routing"
	"github.com/braintrustdata/multiturn-go-rag-demo/tasks"
	"github.com/braintrustdata/multiturn-go-rag-demo/tools"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/trace"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using system environment variables")
	}

	// Setup tracing
	tp := trace.NewTracerProvider()
	defer tp.Shutdown(context.Background()) //nolint:errcheck

	// Set global tracer provider
	otel.SetTracerProvider(tp)

	// Enable W3C baggage propagation (best practice for OTel)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// Initialize Braintrust
	projectName := getEnv("BRAINTRUST_PROJECT", "cabify-whatsapp-bot")
	bt, err := braintrust.New(tp,
		braintrust.WithProject(projectName),
		braintrust.WithBlockingLogin(true),
	)
	if err != nil {
		log.Fatalf("Failed to initialize Braintrust: %v", err)
	}

	fmt.Printf("Cabify WhatsApp Customer Service Bot\n")
	fmt.Printf("Project: %s\n", projectName)
	fmt.Printf("Provider: %s\n", getEnv("LLM_PROVIDER", "openai"))
	fmt.Printf("Channel: WhatsApp Business API\n\n")

	// Run the demo
	if err := runDemo(context.Background(), bt); err != nil {
		log.Fatalf("Demo failed: %v", err)
	}

	// Flush traces
	if err := tp.ForceFlush(context.Background()); err != nil {
		log.Printf("Failed to flush traces: %v", err)
	}

	fmt.Printf("\nDemo completed successfully!\n")
}

func runDemo(ctx context.Context, bt *braintrust.Client) error {
	// Initialize components
	fmt.Println("Initializing components...")

	// 1. Initialize RAG (embeddings and knowledge base)
	embeddingService := rag.NewEmbeddingService()
	articles := rag.GetSupportArticles()

	fmt.Printf("Indexing %d knowledge base articles...\n", len(articles))
	if err := embeddingService.IndexArticles(ctx, articles); err != nil {
		return fmt.Errorf("failed to index articles: %w", err)
	}

	// 2. Initialize tools
	toolRegistry := tools.NewRegistry()
	toolRegistry.Register(tools.NewRideEstimateTool())
	toolRegistry.Register(tools.NewTripHistoryTool())
	toolRegistry.Register(tools.NewKnowledgeBaseTool(embeddingService, articles))

	// 3. Initialize LLM client
	provider := getEnv("LLM_PROVIDER", "openai")
	llmClient, err := llm.NewClient(provider)
	if err != nil {
		return fmt.Errorf("failed to create LLM client: %w", err)
	}

	// 4. Initialize routing agent
	routingAgent := routing.NewAgent(llmClient)

	// 5. Initialize orchestrator
	orchestrator := tasks.NewOrchestrator(llmClient, routingAgent, toolRegistry)

	// 6. Initialize conversation manager with WhatsApp metadata
	whatsappPhone := "+34612345678"
	convID := fmt.Sprintf("whatsapp-%s-%d", whatsappPhone, ctx.Value("timestamp"))
	convManager := conversation.NewManager(convID)

	fmt.Printf("\nWhatsApp Conversation Started\n")
	fmt.Printf("Customer: %s\n", whatsappPhone)
	fmt.Printf("Platform: WhatsApp Business API\n\n")

	// Start conversation (creates root span with WhatsApp context)
	ctx, err = convManager.StartConversation(ctx)
	if err != nil {
		return err
	}
	defer convManager.EndConversation()

	// Define conversation turns - realistic Cabify WhatsApp customer service
	turns := []struct {
		userQuery string
		expected  string
	}{
		{
			userQuery: "Hi! How much would a ride cost from Gran Via 28, Madrid to Barajas Airport?",
			expected:  "Ride estimate tool",
		},
		{
			userQuery: "Can you show me my recent trips?",
			expected:  "Trip history tool",
		},
		{
			userQuery: "What's your cancellation policy? I had to cancel a ride yesterday.",
			expected:  "Knowledge base tool",
		},
		{
			userQuery: "Thanks! Can you summarize what we discussed?",
			expected:  "No tool (uses conversation history)",
		},
	}

	// Process each turn
	for i, turn := range turns {
		fmt.Printf("=== Turn %d ===\n", i+1)
		fmt.Printf("Customer (WhatsApp): %s\n", turn.userQuery)

		// Start turn span
		turnCtx, turnSpan := convManager.StartTurn(ctx, turn.userQuery)

		// Process turn through orchestrator
		result, err := orchestrator.ProcessTurn(turnCtx, turn.userQuery, convManager.GetHistory().GetMessages())
		if err != nil {
			return fmt.Errorf("failed to process turn %d: %w", i+1, err)
		}

		// Display results
		if result.ToolUsed != "" {
			fmt.Printf("Tool: %s\n", result.ToolUsed)
			if result.ToolScore != nil {
				fmt.Printf("Score: %.2f (Completeness: %.2f, Validity: %.2f)\n",
					result.ToolScore.Overall,
					result.ToolScore.Completeness,
					result.ToolScore.Validity,
				)
			}
		} else {
			fmt.Printf("Tool: none\n")
		}

		fmt.Printf("Assistant: %s\n\n", result.LLMResponse)

		// End turn
		convManager.EndTurn(turnSpan, result.ToolUsed, result.ToolResult, result.LLMResponse)
	}

	// Get conversation span for permalink
	fmt.Printf("View trace: %s\n", bt.Permalink(convManager.GetConversationSpan()))

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
