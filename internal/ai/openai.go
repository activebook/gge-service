package ai

import (
	"context"
	"fmt"

	"github.com/gge-service/internal/config"
	"github.com/sashabaranov/go-openai"
)

// OpenAIProvider implements the EmbeddingProvider interface for OpenAI
type OpenAIProvider struct {
	client *openai.Client
	config config.EmbeddingConfig
}

// NewOpenAIProvider creates a new OpenAI embedding provider
func NewOpenAIProvider(cfg config.EmbeddingConfig) (*OpenAIProvider, error) {
	if cfg.Key == "" {
		return nil, fmt.Errorf("API key is required for OpenAI provider")
	}

	var client *openai.Client
	if cfg.BaseURL != "" {
		clientConfig := openai.DefaultConfig(cfg.Key)
		clientConfig.BaseURL = cfg.BaseURL
		client = openai.NewClientWithConfig(clientConfig)
	} else {
		client = openai.NewClient(cfg.Key)
	}

	return &OpenAIProvider{
		client: client,
		config: cfg,
	}, nil
}

// GenerateEmbedding generates embeddings using OpenAI's API
func (p *OpenAIProvider) GenerateEmbedding(ctx context.Context, req EmbeddingRequest) (*EmbeddingResponse, error) {
	// Create embedding request
	embeddingReq := openai.EmbeddingRequest{
		Input: []string{req.Text},
		Model: openai.EmbeddingModel(p.config.Model),
	}

	// Call OpenAI API
	resp, err := p.client.CreateEmbeddings(ctx, embeddingReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create embeddings with OpenAI: %w", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embedding data returned from OpenAI")
	}

	// Convert response to our format
	embedding := resp.Data[0].Embedding
	if len(embedding) == 0 {
		return nil, fmt.Errorf("empty embedding returned from OpenAI")
	}

	return &EmbeddingResponse{
		Text:      req.Text,
		Embedding: embedding,
	}, nil
}

// GetModel returns the model name
func (p *OpenAIProvider) GetModel() string {
	return p.config.Model
}

// GetProvider returns the provider name
func (p *OpenAIProvider) GetProvider() string {
	return "openai"
}

// GetDimensions returns the embedding dimensions for OpenAI models
func (p *OpenAIProvider) GetDimensions() int {
	// OpenAI embedding dimensions based on model
	switch p.config.Model {
	case "text-embedding-3-small":
		return 1536
	case "text-embedding-3-large":
		return 3072
	case "text-embedding-ada-002":
		return 1536
	default:
		return p.config.VectorSize // Use configured size as fallback
	}
}
