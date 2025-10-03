package ai

import (
	"context"
	"fmt"

	"github.com/gge-service/internal/config"
)

// EmbeddingRequest represents a request to generate embeddings
type EmbeddingRequest struct {
	Text     string                 `json:"text"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// EmbeddingResponse represents the response from an embedding provider
type EmbeddingResponse struct {
	Text      string    `json:"text"`
	Embedding []float32 `json:"embedding"`
}

// EmbeddingProvider defines the interface for embedding providers
type EmbeddingProvider interface {
	// GenerateEmbedding generates embeddings for the given text
	GenerateEmbedding(ctx context.Context, req EmbeddingRequest) (*EmbeddingResponse, error)

	// GetModel returns the model name used by this provider
	GetModel() string

	// GetProvider returns the provider name (openai, google)
	GetProvider() string

	// GetDimensions returns the dimensionality of embeddings from this provider
	GetDimensions() int
}

// ProviderFactory creates embedding providers based on configuration
type ProviderFactory struct {
	config *config.Config
}

// NewProviderFactory creates a new provider factory
func NewProviderFactory(cfg *config.Config) *ProviderFactory {
	return &ProviderFactory{config: cfg}
}

// CreateEmbeddingProvider creates an embedding provider based on configuration
func (f *ProviderFactory) CreateEmbeddingProvider() (EmbeddingProvider, error) {
	embedCfg := f.config.Agents.Embedding

	switch embedCfg.Provider {
	case "openai":
		return NewOpenAIProvider(embedCfg)
	case "google":
		return NewGoogleProvider(embedCfg)
	default:
		return nil, fmt.Errorf("unsupported embedding provider: %s", embedCfg.Provider)
	}
}

// GetAvailableProviders returns a list of available provider names
func (f *ProviderFactory) GetAvailableProviders() []string {
	return []string{"openai", "google"}
}

// ValidateProviderConfig validates the configuration for a specific provider
func (f *ProviderFactory) ValidateProviderConfig(provider string) error {
	switch provider {
	case "openai":
		if f.config.Agents.Embedding.Key == "" {
			return fmt.Errorf("API key is required for OpenAI provider")
		}
		if f.config.Agents.Embedding.Model == "" {
			return fmt.Errorf("model is required for OpenAI provider")
		}
	case "google":
		if f.config.Agents.Embedding.Key == "" {
			return fmt.Errorf("API key is required for Google provider")
		}
		if f.config.Agents.Embedding.Model == "" {
			return fmt.Errorf("model is required for Google provider")
		}
	default:
		return fmt.Errorf("unsupported provider: %s", provider)
	}
	return nil
}

// GenerationRequest represents a request to generate content
type GenerationRequest struct {
	Prompt   string                 `json:"prompt"`
	System   string                 `json:"system,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// GenerationResponse represents the response from a generation provider
type GenerationResponse struct {
	Content string `json:"content"`
	Done    bool   `json:"done"`
}

// GenerationProvider defines the interface for content generation providers
type GenerationProvider interface {
	// GenerateContent generates content for the given prompt
	GenerateContent(ctx context.Context, req GenerationRequest) (*GenerationResponse, error)

	// GenerateContentStreaming generates content with streaming callback
	GenerateContentStreaming(ctx context.Context, req GenerationRequest, callback func(chunk string, done bool)) error

	// GetModel returns the model name used by this provider
	GetModel() string

	// GetProvider returns the provider name (openai, google)
	GetProvider() string
}

// CreateGenerationProvider creates a generation provider based on configuration
func (f *ProviderFactory) CreateGenerationProvider() (GenerationProvider, error) {
	genCfg := f.config.Agents.Gen

	switch genCfg.Provider {
	case "openai":
		return NewOpenAIGenProvider(genCfg)
	case "google":
		return NewGoogleGenProvider(genCfg)
	default:
		return nil, fmt.Errorf("unsupported generation provider: %s", genCfg.Provider)
	}
}

// ValidateGenerationProviderConfig validates the configuration for a specific generation provider
func (f *ProviderFactory) ValidateGenerationProviderConfig(provider string) error {
	switch provider {
	case "openai":
		if f.config.Agents.Gen.Key == "" {
			return fmt.Errorf("API key is required for OpenAI generation provider")
		}
		if f.config.Agents.Gen.Model == "" {
			return fmt.Errorf("model is required for OpenAI generation provider")
		}
	case "google":
		if f.config.Agents.Gen.Key == "" {
			return fmt.Errorf("API key is required for Google generation provider")
		}
		if f.config.Agents.Gen.Model == "" {
			return fmt.Errorf("model is required for Google generation provider")
		}
	default:
		return fmt.Errorf("unsupported generation provider: %s", provider)
	}
	return nil
}
