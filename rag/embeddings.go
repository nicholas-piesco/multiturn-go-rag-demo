package rag

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

// EmbeddingService handles embedding generation and storage
type EmbeddingService struct {
	client openai.Client
	cache  map[string][]float32 // articleID -> embedding vector
	model  string
}

// NewEmbeddingService creates a new embedding service
func NewEmbeddingService() *EmbeddingService {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		panic("OPENAI_API_KEY environment variable is required for embeddings")
	}

	return &EmbeddingService{
		client: openai.NewClient(option.WithAPIKey(apiKey)),
		cache:  make(map[string][]float32),
		model:  "text-embedding-3-small",
	}
}

// GenerateEmbedding generates an embedding for the given text
func (s *EmbeddingService) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, "generate_embedding")
	defer span.End()

	span.SetAttributes(
		attribute.String("model", s.model),
		attribute.Int("text_length", len(text)),
	)

	resp, err := s.client.Embeddings.New(ctx, openai.EmbeddingNewParams{
		Input: openai.EmbeddingNewParamsInputUnion{
			OfArrayOfStrings: []string{text},
		},
		Model: openai.EmbeddingModelTextEmbedding3Small,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embedding data returned")
	}

	// Convert []float64 to []float32
	embedding64 := resp.Data[0].Embedding
	embedding32 := make([]float32, len(embedding64))
	for i, v := range embedding64 {
		embedding32[i] = float32(v)
	}

	span.SetAttributes(
		attribute.Int("embedding_dimensions", len(embedding32)),
	)

	return embedding32, nil
}

// IndexArticles generates and caches embeddings for all articles
func (s *EmbeddingService) IndexArticles(ctx context.Context, articles []Article) error {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, "index_articles")
	defer span.End()

	span.SetAttributes(
		attribute.Int("article_count", len(articles)),
	)

	// Try to load from cache first
	cacheDir := "embeddings_cache"
	cacheFile := filepath.Join(cacheDir, "embeddings.json")

	if _, err := os.Stat(cacheFile); err == nil {
		// Load from cache
		data, err := os.ReadFile(cacheFile)
		if err == nil {
			var cache map[string][]float32
			if err := json.Unmarshal(data, &cache); err == nil {
				s.cache = cache
				span.SetAttributes(attribute.Bool("loaded_from_cache", true))
				return nil
			}
		}
	}

	// Generate embeddings
	for i, article := range articles {
		// Combine title and content for better semantic representation
		text := fmt.Sprintf("%s\n\n%s", article.Title, article.Content)
		embedding, err := s.GenerateEmbedding(ctx, text)
		if err != nil {
			return fmt.Errorf("failed to generate embedding for article %s: %w", article.ID, err)
		}
		s.cache[article.ID] = embedding

		span.AddEvent(fmt.Sprintf("Indexed article %d/%d: %s", i+1, len(articles), article.ID))
	}

	// Save to cache
	if err := os.MkdirAll(cacheDir, 0755); err == nil {
		data, err := json.Marshal(s.cache)
		if err == nil {
			_ = os.WriteFile(cacheFile, data, 0644)
		}
	}

	span.SetAttributes(attribute.Bool("loaded_from_cache", false))
	return nil
}

// Search finds the most similar articles to the query
func (s *EmbeddingService) Search(ctx context.Context, query string, articles []Article, topK int) ([]Document, error) {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, "embedding_search")
	defer span.End()

	span.SetAttributes(
		attribute.String("query", query),
		attribute.Int("top_k", topK),
	)

	// Generate query embedding
	queryEmbedding, err := s.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	// Calculate cosine distances
	type result struct {
		article  Article
		distance float64
	}

	results := make([]result, 0, len(articles))
	for _, article := range articles {
		embedding, ok := s.cache[article.ID]
		if !ok {
			continue
		}

		distance := cosineDistance(queryEmbedding, embedding)
		results = append(results, result{article: article, distance: distance})
	}

	// Sort by distance (lower is better)
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].distance < results[i].distance {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	// Take top K
	if topK > len(results) {
		topK = len(results)
	}
	docs := make([]Document, topK)
	for i := 0; i < topK; i++ {
		docs[i] = Document{
			Article:  results[i].article,
			Distance: results[i].distance,
		}
	}

	span.SetAttributes(
		attribute.Int("results_count", len(docs)),
	)

	return docs, nil
}

// cosineDistance calculates the cosine distance between two vectors
// Returns 1 - cosine_similarity, so lower values mean more similar
func cosineDistance(a, b []float32) float64 {
	if len(a) != len(b) {
		return 1.0 // Maximum distance
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 1.0
	}

	similarity := dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
	return 1.0 - similarity
}
