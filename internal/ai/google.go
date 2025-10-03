package ai

import (
	"context"
	"fmt"

	"github.com/gge-service/internal/config"
	"google.golang.org/genai"
)

// GoogleProvider implements the EmbeddingProvider interface for Google GenAI
type GoogleProvider struct {
	client *genai.Client
	config config.EmbeddingConfig
}

// NewGoogleProvider creates a new Google GenAI embedding provider
func NewGoogleProvider(cfg config.EmbeddingConfig) (*GoogleProvider, error) {
	if cfg.Key == "" {
		return nil, fmt.Errorf("API key is required for Google provider")
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: cfg.Key,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Google GenAI client: %w", err)
	}

	return &GoogleProvider{
		client: client,
		config: cfg,
	}, nil
}

// GenerateEmbedding generates embeddings using Google GenAI's API
func (p *GoogleProvider) GenerateEmbedding(ctx context.Context, req EmbeddingRequest) (*EmbeddingResponse, error) {
	// Create content for embedding
	contents := []*genai.Content{
		genai.NewContentFromText(req.Text, genai.RoleUser),
	}

	// Set default model if not specified
	model := p.config.Model
	if model == "" {
		model = "gemini-embedding-001"
	}

	// Call Google GenAI API for embeddings
	outputDim := int32(p.config.VectorSize)
	embedCfg := genai.EmbedContentConfig{
		TaskType:             "SEMANTIC_SIMILARITY",
		OutputDimensionality: &outputDim,
	}
	result, err := p.client.Models.EmbedContent(ctx, model, contents, &embedCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create embeddings with Google GenAI: %w", err)
	}

	if len(result.Embeddings) == 0 {
		return nil, fmt.Errorf("no embedding data returned from Google GenAI")
	}

	// Convert float32 values to float64 for consistency
	embedding := result.Embeddings[0].Values

	return &EmbeddingResponse{
		Text:      req.Text,
		Embedding: embedding,
	}, nil
}

// GetModel returns the model name
func (p *GoogleProvider) GetModel() string {
	return p.config.Model
}

// GetProvider returns the provider name
func (p *GoogleProvider) GetProvider() string {
	return "google"
}

// GetDimensions returns the embedding dimensions for Google models
func (p *GoogleProvider) GetDimensions() int {
	// Google GenAI embedding dimensions based on model
	switch p.config.Model {
	case "embedding-001":
		return 768
	case "text-embedding-004":
		return 768
	case "text-embedding-preview-0815":
		return 768
	default:
		return p.config.VectorSize // Use configured size as fallback
	}
}
