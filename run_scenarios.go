package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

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

// Scenario represents a conversation scenario
type Scenario struct {
	Name        string
	PhoneNumber string
	Turns       []string
}

// GetScenarios returns 20 diverse Cabify customer service scenarios
func GetScenarios() []Scenario {
	return []Scenario{
		{
			Name:        "Price Check - Airport",
			PhoneNumber: "+34612345001",
			Turns: []string{
				"Hi! How much would a ride cost from Gran Via 28, Madrid to Barajas Airport?",
				"Is surge pricing active right now?",
			},
		},
		{
			Name:        "Trip History Inquiry",
			PhoneNumber: "+34612345002",
			Turns: []string{
				"Can you show me my recent trips?",
				"How much did I spend on rides last month?",
			},
		},
		{
			Name:        "Cancellation Policy Question",
			PhoneNumber: "+34612345003",
			Turns: []string{
				"What's your cancellation policy? I had to cancel a ride yesterday",
				"Was I charged a cancellation fee?",
			},
		},
		{
			Name:        "Payment Method Update",
			PhoneNumber: "+34612345004",
			Turns: []string{
				"How do I update my payment method?",
				"Do you accept PayPal?",
			},
		},
		{
			Name:        "Ride Type Comparison",
			PhoneNumber: "+34612345005",
			Turns: []string{
				"What's the difference between standard and premium rides?",
				"How much would a premium ride cost from Atocha to Retiro?",
			},
		},
		{
			Name:        "Driver Rating Issue",
			PhoneNumber: "+34612345006",
			Turns: []string{
				"How does the driver rating system work?",
				"Can I change a rating I gave to a driver?",
			},
		},
		{
			Name:        "Promo Code Question",
			PhoneNumber: "+34612345007",
			Turns: []string{
				"Do you have any promo codes for new users?",
				"How do I apply a promo code to my ride?",
			},
		},
		{
			Name:        "Safety Features Inquiry",
			PhoneNumber: "+34612345008",
			Turns: []string{
				"What safety features do you have for riders?",
				"How do I share my trip with a friend?",
			},
		},
		{
			Name:        "Lost Item Report",
			PhoneNumber: "+34612345009",
			Turns: []string{
				"I left my phone in the car. How can I contact the driver?",
				"Do you have a lost and found service?",
			},
		},
		{
			Name:        "Business Account Setup",
			PhoneNumber: "+34612345010",
			Turns: []string{
				"How do I set up a Cabify Business account?",
				"Can I get invoices for all company rides?",
			},
		},
		{
			Name:        "Scheduled Ride Booking",
			PhoneNumber: "+34612345011",
			Turns: []string{
				"Can I schedule a ride for tomorrow morning at 7 AM?",
				"How far in advance can I book a ride?",
			},
		},
		{
			Name:        "Airport Pickup Process",
			PhoneNumber: "+34612345012",
			Turns: []string{
				"How does airport pickup work? I'm landing at terminal 4",
				"Where should I wait for my driver?",
			},
		},
		{
			Name:        "Fare Dispute",
			PhoneNumber: "+34612345013",
			Turns: []string{
				"I was charged €50 for a ride that should cost €25. Can you help?",
				"How long does it take to review a fare dispute?",
			},
		},
		{
			Name:        "Multiple Stop Ride",
			PhoneNumber: "+34612345014",
			Turns: []string{
				"Can I add multiple stops during my ride?",
				"How much extra does each stop cost?",
			},
		},
		{
			Name:        "Accessible Ride Request",
			PhoneNumber: "+34612345015",
			Turns: []string{
				"Do you have wheelchair-accessible vehicles?",
				"How do I request an accessible ride?",
			},
		},
		{
			Name:        "App Technical Issue",
			PhoneNumber: "+34612345016",
			Turns: []string{
				"The app keeps crashing when I try to book a ride",
				"What should I do if the app won't accept my payment?",
			},
		},
		{
			Name:        "Driver No-Show Complaint",
			PhoneNumber: "+34612345017",
			Turns: []string{
				"My driver never showed up but I was charged. What can I do?",
				"How do I report a no-show driver?",
			},
		},
		{
			Name:        "Price Estimate and History",
			PhoneNumber: "+34612345018",
			Turns: []string{
				"How much is a ride from Sol to Salamanca district?",
				"Show me my last 5 trips",
				"Thanks!",
			},
		},
		{
			Name:        "Multi-City Usage",
			PhoneNumber: "+34612345019",
			Turns: []string{
				"Does Cabify work in Barcelona?",
				"Will my Madrid payment method work in other cities?",
			},
		},
		{
			Name:        "Complex Multi-Turn",
			PhoneNumber: "+34612345020",
			Turns: []string{
				"Hi, I need to get to the airport from Gran Via",
				"What's the estimated cost?",
				"Do I need to tip the driver?",
				"Can you show me my recent trips?",
			},
		},
	}
}

func runScenario(ctx context.Context, bt *braintrust.Client, scenario Scenario, orchestrator *tasks.Orchestrator) {
	fmt.Printf("\n%s\n", strings.Repeat("=", 80))
	fmt.Printf("SCENARIO: %s\n", scenario.Name)
	fmt.Printf("Customer: %s\n", scenario.PhoneNumber)
	fmt.Printf("%s\n", strings.Repeat("=", 80))

	// Create conversation manager
	conversationID := fmt.Sprintf("whatsapp-%s-%d", scenario.PhoneNumber, 1)
	manager := conversation.NewManager(conversationID)

	// Start conversation span
	ctx, err := manager.StartConversation(ctx)
	if err != nil {
		log.Printf("Failed to start conversation: %v", err)
		return
	}
	defer manager.EndConversation()

	// Process each turn
	for i, query := range scenario.Turns {
		fmt.Printf("\n=== Turn %d ===\n", i+1)
		fmt.Printf("Customer (WhatsApp): %s\n", query)

		// Start turn span
		turnCtx, turnSpan := manager.StartTurn(ctx, query)

		// Process turn through orchestrator
		result, err := orchestrator.ProcessTurn(turnCtx, query, manager.GetHistory().GetMessages())
		if err != nil {
			log.Printf("Turn processing error: %v", err)
			turnSpan.End()
			continue
		}

		// Display results
		if result.ToolUsed != "" && result.ToolUsed != "none" {
			fmt.Printf("Tool: %s\n", result.ToolUsed)
			if result.ToolScore != nil {
				fmt.Printf("Score: %.2f (Completeness: %.2f, Validity: %.2f)\n",
					result.ToolScore.Overall,
					result.ToolScore.Completeness,
					result.ToolScore.Validity)
			}
		}
		fmt.Printf("Assistant: %s\n", result.LLMResponse)

		// End turn
		manager.EndTurn(turnSpan, result.ToolUsed, result.ToolResult, result.LLMResponse)
	}
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using system environment variables")
	}

	// Setup tracing
	tp := trace.NewTracerProvider()
	defer tp.Shutdown(context.Background())

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// Initialize Braintrust
	projectName := getEnv("BRAINTRUST_PROJECT", "multi-turn-rag-demo")
	bt, err := braintrust.New(tp,
		braintrust.WithProject(projectName),
		braintrust.WithBlockingLogin(true),
	)
	if err != nil {
		log.Fatalf("Failed to initialize Braintrust: %v", err)
	}

	fmt.Println("Cabify WhatsApp Customer Service Bot - Multi-Scenario Runner")
	fmt.Printf("Project: %s\n", projectName)
	fmt.Println()
	fmt.Println("Running 20 diverse customer service scenarios...")
	fmt.Println()

	// Initialize components
	provider := getEnv("LLM_PROVIDER", "openai")
	llmClient, err := llm.NewClient(provider)
	if err != nil {
		log.Fatalf("Failed to create LLM client: %v", err)
	}

	// Initialize embeddings and RAG
	fmt.Println("Initializing components...")
	embeddingService := rag.NewEmbeddingService()

	fmt.Println("Indexing knowledge base articles...")
	articles := rag.GetSupportArticles()
	if err := embeddingService.IndexArticles(context.Background(), articles); err != nil {
		log.Fatalf("Failed to index articles: %v", err)
	}

	// Initialize tools
	toolRegistry := tools.NewRegistry()
	toolRegistry.Register(tools.NewRideEstimateTool())
	toolRegistry.Register(tools.NewTripHistoryTool())
	toolRegistry.Register(tools.NewKnowledgeBaseTool(embeddingService, articles))

	// Initialize routing agent
	routingAgent := routing.NewAgent(llmClient)

	// Initialize orchestrator
	orchestrator := tasks.NewOrchestrator(llmClient, routingAgent, toolRegistry)

	// Get and run all scenarios
	scenarios := GetScenarios()
	ctx := context.Background()

	for i, scenario := range scenarios {
		fmt.Printf("\n[%d/%d] Running scenario: %s\n", i+1, len(scenarios), scenario.Name)
		runScenario(ctx, bt, scenario, orchestrator)
	}

	fmt.Printf("\n%s\n", strings.Repeat("=", 80))
	fmt.Printf("All %d scenarios completed successfully!\n", len(scenarios))
	fmt.Printf("%s\n", strings.Repeat("=", 80))
	fmt.Println()
	fmt.Println("View all traces at: https://www.braintrust.dev/app")
	fmt.Printf("Project: %s\n", projectName)
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
