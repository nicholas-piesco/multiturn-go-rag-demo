package rag

// Article represents a knowledge base article
type Article struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	Content  string            `json:"content"`
	Category string            `json:"category"`
	Tags     []string          `json:"tags"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Document represents a retrieved document with similarity score
type Document struct {
	Article  Article `json:"article"`
	Distance float64 `json:"distance"` // Cosine distance (lower is better)
}

// Embedding represents a vector embedding
type Embedding struct {
	ArticleID string    `json:"article_id"`
	Vector    []float32 `json:"vector"`
}
