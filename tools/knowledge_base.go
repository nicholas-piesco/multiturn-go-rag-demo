package tools

import (
	"context"
	"fmt"

	"github.com/braintrustdata/multiturn-go-rag-demo/rag"
	"go.opentelemetry.io/otel"
)

// KnowledgeBaseTool provides RAG-based knowledge base search
type KnowledgeBaseTool struct {
	embeddings *rag.EmbeddingService
	articles   []rag.Article
}

// NewKnowledgeBaseTool creates a new knowledge base tool
func NewKnowledgeBaseTool(embeddings *rag.EmbeddingService, articles []rag.Article) *KnowledgeBaseTool {
	return &KnowledgeBaseTool{
		embeddings: embeddings,
		articles:   articles,
	}
}

// Name returns the tool name
func (t *KnowledgeBaseTool) Name() string {
	return "knowledge_base"
}

// Description returns the tool description
func (t *KnowledgeBaseTool) Description() string {
	return "Search the customer support knowledge base for relevant information. Input: {\"query\": \"search query\"}"
}

// Execute searches the knowledge base
func (t *KnowledgeBaseTool) Execute(ctx context.Context, input map[string]any) (map[string]any, error) {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, "tool.knowledge_base")
	defer span.End()

	// Set span type as tool
	_ = SetJSONAttr(span, "braintrust.span_attributes", map[string]string{"type": "tool"})

	// Set input
	_ = SetJSONAttr(span, "braintrust.input_json", input)

	// Extract query
	query, ok := input["query"].(string)
	if !ok {
		return nil, fmt.Errorf("query parameter is required")
	}

	// Search using embeddings (creates nested span)
	docs, err := t.embeddings.Search(ctx, query, t.articles, 3)
	if err != nil {
		return nil, fmt.Errorf("failed to search knowledge base: %w", err)
	}

	// Format results
	results := make([]map[string]any, len(docs))
	for i, doc := range docs {
		results[i] = map[string]any{
			"id":       doc.Article.ID,
			"title":    doc.Article.Title,
			"content":  doc.Article.Content,
			"category": doc.Article.Category,
			"distance": doc.Distance,
		}
	}

	output := map[string]any{
		"query":   query,
		"results": results,
		"count":   len(results),
	}

	// Set output
	_ = SetJSONAttr(span, "braintrust.output_json", output)

	return output, nil
}
