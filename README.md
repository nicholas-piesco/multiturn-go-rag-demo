# Braintrust Go SDK Multi-Turn RAG Demo

This repository demonstrates how to build multi-turn conversation systems with RAG, tool calling, and distributed tracing using the [Braintrust Go SDK](https://github.com/braintrustdata/braintrust-sdk-go).

## What's Included

This repo includes a WhatsApp customer service bot example demonstrating:
- Multi-turn conversations with hierarchical span nesting
- RAG (Retrieval-Augmented Generation) with OpenAI embeddings
- LLM-powered routing agent for intelligent tool selection
- Tool execution (ride estimates, trip history, knowledge base search)
- Automatic quality scoring for tool outputs
- Multi-provider LLM support (OpenAI and Anthropic)
- 20 diverse conversation scenarios for testing

## Architecture

```
Session (root)
└── Conversation
    ├── Turn 1
    │   ├── Pipeline
    │   │   ├── Routing Agent (LLM decides tool)
    │   │   ├── Weather Tool
    │   │   │   └── Score
    │   │   └── LLM Response
    │   └── Turn Metadata
    ├── Turn 2
    │   ├── Pipeline
    │   │   ├── Routing Agent
    │   │   ├── Calculator Tool
    │   │   │   └── Score
    │   │   └── LLM Response
    │   └── Turn Metadata
    ├── Turn 3
    │   ├── Pipeline
    │   │   ├── Routing Agent
    │   │   ├── Knowledge Base Tool
    │   │   │   ├── Embedding Search
    │   │   │   └── Score
    │   │   └── LLM Response
    │   └── Turn Metadata
    └── Turn 4 (summary, no tools)
        ├── Pipeline
        │   ├── Routing Agent
        │   └── LLM Response (uses conversation history)
        └── Turn Metadata
```

## Features

### 1. RAG with Embeddings
- **18 customer support articles** (pricing, account, technical, refunds, getting-started)
- **OpenAI text-embedding-3-small** for semantic search
- **In-memory vector store** with cosine similarity
- **Embedding caching** to avoid regenerating embeddings

### 2. Routing Agent
- **LLM-based tool selection**: The routing agent uses an LLM to intelligently decide which tool to call
- **Dynamic routing prompts**: Generated based on available tools
- **Confidence scoring**: Evaluates routing decisions

### 3. Tools
- **Weather Tool**: Mock weather API with data for common cities
- **Calculator Tool**: Statistical calculations (mean, min, max, sum, stddev)
- **Knowledge Base Tool**: RAG-powered semantic search over support articles

### 4. Multi-Provider LLM Support
- **OpenAI**: GPT-4o-mini (fast, cost-effective)
- **Anthropic**: Claude Sonnet 4.5 (powerful reasoning)
- **Configurable**: Switch providers via environment variable

### 5. Distributed Tracing
- **Hierarchical spans**: Conversation → Turn → Pipeline → Tool → Score
- **Automatic instrumentation**: LLM calls traced via middleware
- **Span types**: Proper `type="tool"`, `type="score"`, `type="task"` attributes
- **Braintrust integration**: View complete trace hierarchy in dashboard

## Project Structure

```
multiturn-go-rag-demo/
├── main.go                        # Entry point - 4-turn conversation demo
├── go.mod                         # Dependencies
├── .env.example                   # Environment configuration template
├── Makefile                       # Build commands
├── README.md                      # This file
├── conversation/
│   ├── manager.go                 # Conversation and turn tracking with spans
│   ├── history.go                 # Message history management
│   └── types.go                   # Conversation data structures
├── routing/
│   ├── agent.go                   # LLM-based routing agent
│   ├── classifier.go              # Routing prompt templates
│   └── types.go                   # Routing types
├── tools/
│   ├── weather.go                 # Weather tool (mock data)
│   ├── calculator.go              # Statistical calculator
│   ├── knowledge_base.go          # RAG search tool
│   ├── registry.go                # Tool registry
│   └── types.go                   # Tool interfaces
├── rag/
│   ├── embeddings.go              # OpenAI embeddings + in-memory search
│   ├── knowledge_base.go          # 18 customer support articles
│   └── types.go                   # RAG types
├── llm/
│   ├── client.go                  # Multi-provider unified client
│   ├── openai.go                  # OpenAI implementation
│   ├── anthropic.go               # Anthropic implementation
│   ├── messages.go                # Message format conversion
│   └── types.go                   # LLM types
└── tasks/
    ├── orchestrator.go            # Pipeline orchestration
    ├── scorer.go                  # Tool quality scoring
    └── types.go                   # Task types
```

## Prerequisites

- **Go 1.23+**
- **OpenAI API key** (for embeddings and/or LLM)
- **Anthropic API key** (optional, for Claude)
- **Braintrust API key** and project

## Setup

### 1. Clone or navigate to the project

```bash
cd multiturn-go-rag-demo
```

### 2. Set environment variables

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

Edit `.env`:

```bash
# Braintrust Configuration
BRAINTRUST_API_KEY=your_braintrust_api_key_here
BRAINTRUST_PROJECT=multi-turn-rag-demo

# LLM Provider (openai or anthropic)
LLM_PROVIDER=openai

# OpenAI Configuration (required for embeddings + OpenAI LLM)
OPENAI_API_KEY=your_openai_api_key_here

# Anthropic Configuration (optional, only if using Anthropic LLM)
ANTHROPIC_API_KEY=your_anthropic_api_key_here
```

**Important**: OpenAI API key is **always required** for embeddings, even if you use Anthropic for the LLM.

### 3. Install dependencies

```bash
go mod tidy
```

### 4. Run the demo

```bash
go run main.go
```

Or use the Makefile:

```bash
make run
```

## Expected Output

```
Multi-Turn RAG Demo
Project: multi-turn-rag-demo
Provider: openai

Initializing components...
Indexing 18 knowledge base articles...

Starting multi-turn conversation...

═══ Turn 1 ═══
User: What's the weather like in San Francisco?
Tool: weather
Score: 1.00 (Completeness: 1.00, Validity: 1.00)
Assistant: The weather in San Francisco is partly cloudy with a temperature of 65°F...

═══ Turn 2 ═══
User: Calculate the average of these numbers: 10, 20, 30, 40, 50
Tool: calculator
Score: 1.00 (Completeness: 1.00, Validity: 1.00)
Assistant: The average of the numbers 10, 20, 30, 40, and 50 is 30.0...

═══ Turn 3 ═══
User: What is your refund policy?
Tool: knowledge_base
Score: 1.00 (Completeness: 1.00, Validity: 1.00)
Assistant: We offer a 30-day money-back guarantee for all paid plans...

═══ Turn 4 ═══
User: Can you summarize what we've discussed so far?
Tool: none
Assistant: Certainly! We've discussed: 1) The weather in San Francisco...

View trace: https://www.braintrust.dev/app/.../logs?r=...&s=...

Demo completed successfully!
```

## Switching LLM Providers

### Use OpenAI

```bash
export LLM_PROVIDER=openai
go run main.go
```

### Use Anthropic

```bash
export LLM_PROVIDER=anthropic
go run main.go
```

**Note**: Both providers require the OpenAI API key for embeddings.

## Trace Hierarchy in Braintrust

The demo creates a rich hierarchical trace structure:

1. **Session Span** (root): Entire demo execution
2. **Conversation Span**: Groups all turns
3. **Turn Spans**: Each conversation turn (4 total)
4. **Pipeline Spans**: Orchestration for each turn
5. **Routing Spans**: LLM routing decisions
6. **Tool Spans** (`type="tool"`): Tool executions
7. **Embedding Spans**: Vector search operations
8. **Score Spans** (`type="score"`): Quality evaluation
9. **LLM Spans** (`type="llm"`): Chat completions

All spans are properly nested and include input/output, metadata, and timing information.

## Knowledge Base Content

The demo includes 18 customer support articles organized into 5 categories:

- **Pricing** (4 articles): Plans, billing, upgrades, API usage
- **Account** (4 articles): Registration, team management, 2FA, deletion
- **Technical** (4 articles): API keys, errors, rate limits, webhooks
- **Refunds** (3 articles): Policy, cancellation, disputes
- **Getting Started** (3 articles): Quick start, SDK, dashboard

## Customization

### Add New Tools

1. Create a new tool in `tools/`:

```go
type MyTool struct{}

func (t *MyTool) Name() string {
	return "my_tool"
}

func (t *MyTool) Description() string {
	return "Description of what my tool does"
}

func (t *MyTool) Execute(ctx context.Context, input map[string]any) (map[string]any, error) {
	// Tool logic here
	return output, nil
}
```

2. Register it in `main.go`:

```go
toolRegistry.Register(&MyTool{})
```

### Add More Conversation Turns

Edit the `turns` slice in `main.go`:

```go
turns := []struct {
	userQuery string
	expected  string
}{
	// ... existing turns ...
	{
		userQuery: "Your new question here",
		expected:  "Expected tool or behavior",
	},
}
```

### Modify Knowledge Base

Edit `rag/knowledge_base.go` to add or modify articles.

## Development

### Build

```bash
make build
```

### Format Code

```bash
make fmt
```

### Clean

```bash
make clean
```
## References

- **Documentation**:
  - [Braintrust Go SDK](https://github.com/braintrustdata/braintrust-sdk-go)
  - [Braintrust Docs](https://www.braintrust.dev/docs)
  - [OpenAI Go SDK](https://github.com/openai/openai-go)
  - [Anthropic Go SDK](https://github.com/anthropics/anthropic-sdk-go)

**Built with the Braintrust Go SDK**