package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gge-service/internal/config"
	"github.com/gge-service/pkg/logger"
)

// EmbeddingService handles embedding operations using various providers
type EmbeddingService struct {
	provider        EmbeddingProvider
	providerFactory *ProviderFactory
	logger          *logger.Logger
}

// NewEmbeddingService creates a new embedding service
func NewEmbeddingService(cfg *config.Config, log *logger.Logger) (*EmbeddingService, error) {
	factory := NewProviderFactory(cfg)

	// Validate provider configuration
	if err := factory.ValidateProviderConfig(cfg.Agents.Embedding.Provider); err != nil {
		return nil, fmt.Errorf("invalid provider configuration: %w", err)
	}

	// Create provider
	provider, err := factory.CreateEmbeddingProvider()
	if err != nil {
		return nil, fmt.Errorf("failed to create embedding provider: %w", err)
	}

	return &EmbeddingService{
		provider:        provider,
		providerFactory: factory,
		logger:          log,
	}, nil
}

// GenerateEmbedding generates embeddings for the given text
func (s *EmbeddingService) GenerateEmbedding(ctx context.Context, text string) (*EmbeddingResponse, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	s.logger.Infof("Generating embedding using %s provider, model: %s",
		s.provider.GetProvider(), s.provider.GetModel())

	start := time.Now()

	req := EmbeddingRequest{
		Text: text,
	}

	resp, err := s.provider.GenerateEmbedding(ctx, req)
	if err != nil {
		s.logger.Errorf("Failed to generate embedding: %v", err)
		return nil, fmt.Errorf("embedding generation failed: %w", err)
	}

	duration := time.Since(start)
	s.logger.Infof("Embedding generated successfully in %v - dimensions: %d",
		duration, len(resp.Embedding))

	return resp, nil
}

// GenerateMultipleEmbeddings generates embeddings for multiple texts
func (s *EmbeddingService) GenerateMultipleEmbeddings(ctx context.Context, texts []string) ([]*EmbeddingResponse, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("texts cannot be empty")
	}

	s.logger.Infof("Generating embeddings for %d texts using %s provider",
		len(texts), s.provider.GetProvider())

	var responses []*EmbeddingResponse

	for i, text := range texts {
		resp, err := s.GenerateEmbedding(ctx, text)
		if err != nil {
			return nil, fmt.Errorf("failed to generate embedding for text %d: %w", i, err)
		}
		responses = append(responses, resp)
	}

	s.logger.Infof("Successfully generated embeddings for %d texts", len(responses))
	return responses, nil
}

// GetProviderInfo returns information about the current provider
func (s *EmbeddingService) GetProviderInfo() map[string]interface{} {
	return map[string]interface{}{
		"provider":   s.provider.GetProvider(),
		"model":      s.provider.GetModel(),
		"dimensions": s.provider.GetDimensions(),
	}
}

// SwitchProvider switches to a different embedding provider
func (s *EmbeddingService) SwitchProvider(providerName string, cfg *config.Config) error {
	s.logger.Infof("Switching embedding provider to: %s", providerName)

	// Update config
	cfg.Agents.Embedding.Provider = providerName

	// Validate new provider config
	if err := s.providerFactory.ValidateProviderConfig(providerName); err != nil {
		return fmt.Errorf("invalid provider configuration: %w", err)
	}

	// Create new provider
	newProvider, err := s.providerFactory.CreateEmbeddingProvider()
	if err != nil {
		return fmt.Errorf("failed to create new provider: %w", err)
	}

	// Switch to new provider
	s.provider = newProvider
	s.logger.Infof("Successfully switched to %s provider", providerName)

	return nil
}

// GetAvailableProviders returns list of available providers
func (s *EmbeddingService) GetAvailableProviders() []string {
	return s.providerFactory.GetAvailableProviders()
}

// ValidateText checks if text is suitable for embedding
func (s *EmbeddingService) ValidateText(text string) error {
	if text == "" {
		return fmt.Errorf("text cannot be empty")
	}

	// Basic length check (most providers have limits)
	if len(text) > 8192 {
		return fmt.Errorf("text too long (max 8192 characters)")
	}

	return nil
}

// GenService handles content generation operations using various providers
type GenService struct {
	provider        GenerationProvider
	providerFactory *ProviderFactory
	logger          *logger.Logger
}

// NewGenService creates a new generation service
func NewGenService(cfg *config.Config, log *logger.Logger) (*GenService, error) {
	factory := NewProviderFactory(cfg)

	// Validate provider configuration
	if err := factory.ValidateGenerationProviderConfig(cfg.Agents.Gen.Provider); err != nil {
		return nil, fmt.Errorf("invalid generation provider configuration: %w", err)
	}

	// Create provider
	provider, err := factory.CreateGenerationProvider()
	if err != nil {
		return nil, fmt.Errorf("failed to create generation provider: %w", err)
	}

	return &GenService{
		provider:        provider,
		providerFactory: factory,
		logger:          log,
	}, nil
}

// GenerateContent generates content for the given prompt
func (s *GenService) GenerateContent(ctx context.Context, prompt string) (*GenerationResponse, error) {
	if prompt == "" {
		return nil, fmt.Errorf("prompt cannot be empty")
	}

	s.logger.Infof("Generating content using %s provider, model: %s",
		s.provider.GetProvider(), s.provider.GetModel())

	start := time.Now()

	req := GenerationRequest{
		Prompt: prompt,
	}

	resp, err := s.provider.GenerateContent(ctx, req)
	if err != nil {
		s.logger.Errorf("Failed to generate content: %v", err)
		return nil, fmt.Errorf("content generation failed: %w", err)
	}

	duration := time.Since(start)
	s.logger.Infof("Content generated successfully in %v - length: %d characters",
		duration, len(resp.Content))

	return resp, nil
}

// GetProviderInfo returns information about the current provider
func (s *GenService) GetProviderInfo() map[string]interface{} {
	return map[string]interface{}{
		"provider": s.provider.GetProvider(),
		"model":    s.provider.GetModel(),
	}
}

// SwitchProvider switches to a different generation provider
func (s *GenService) SwitchProvider(providerName string, cfg *config.Config) error {
	s.logger.Infof("Switching generation provider to: %s", providerName)

	// Update config
	cfg.Agents.Gen.Provider = providerName

	// Validate new provider config
	if err := s.providerFactory.ValidateGenerationProviderConfig(providerName); err != nil {
		return fmt.Errorf("invalid provider configuration: %w", err)
	}

	// Create new provider
	newProvider, err := s.providerFactory.CreateGenerationProvider()
	if err != nil {
		return fmt.Errorf("failed to create new provider: %w", err)
	}

	// Switch to new provider
	s.provider = newProvider
	s.logger.Infof("Successfully switched to %s generation provider", providerName)

	return nil
}

// GetAvailableProviders returns list of available providers
func (s *GenService) GetAvailableProviders() []string {
	return s.providerFactory.GetAvailableProviders()
}

// ValidatePrompt checks if prompt is suitable for generation
func (s *GenService) ValidatePrompt(prompt string) error {
	if prompt == "" {
		return fmt.Errorf("prompt cannot be empty")
	}

	// Basic length check (most providers have limits)
	if len(prompt) > 32000 {
		return fmt.Errorf("prompt too long (max 32000 characters)")
	}

	return nil
}

// GenerateContentStreaming generates content with streaming callback
func (s *GenService) GenerateContentStreaming(ctx context.Context, prompt string, callback func(content string, done bool)) error {
	if prompt == "" {
		return fmt.Errorf("prompt cannot be empty")
	}

	s.logger.Infof("Generating streaming content using %s provider, model: %s",
		s.provider.GetProvider(), s.provider.GetModel())

	req := GenerationRequest{
		Prompt: prompt,
	}

	// Call provider with streaming callback
	return s.provider.GenerateContentStreaming(ctx, req, callback)
}

// ToolService handles tool calling operations using various providers
type ToolService struct {
	provider        ToolProvider
	providerFactory *ProviderFactory
	logger          *logger.Logger
	config          *config.Config
}

// ToolProvider defines the interface for tool calling providers
type ToolProvider interface {
	// CallTools calls tools based on the given prompt
	CallTools(ctx context.Context, prompt string, tools []ToolDefinition) ([]ToolCall, error)

	// GetModel returns the model name used by this provider
	GetModel() string

	// GetProvider returns the provider name (openai, google)
	GetProvider() string
}

// ToolDefinition represents a tool/function definition
type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// ToolCall represents a tool call response
type ToolCall struct {
	Function   string                 `json:"function"`
	Parameters map[string]interface{} `json:"parameters"`
	ID         string                 `json:"id,omitempty"`
}

// NewToolService creates a new tool service
func NewToolService(cfg *config.Config, log *logger.Logger) (*ToolService, error) {
	factory := NewProviderFactory(cfg)

	// For now, we'll use the same provider as generation
	// In the future, this could be a separate tool-specific provider
	provider, err := factory.CreateGenerationProvider()
	if err != nil {
		return nil, fmt.Errorf("failed to create tool provider: %w", err)
	}

	return &ToolService{
		provider:        provider.(ToolProvider), // Type assertion - we'll need to update providers to implement ToolProvider
		providerFactory: factory,
		logger:          log,
		config:          cfg,
	}, nil
}

// CallTools calls tools based on the given prompt
func (s *ToolService) CallTools(ctx context.Context, prompt string) ([]ToolCall, error) {
	if prompt == "" {
		return nil, fmt.Errorf("prompt cannot be empty")
	}

	s.logger.Infof("Calling tools using %s provider, model: %s",
		s.provider.GetProvider(), s.provider.GetModel())

	// Parse tools from config
	tools, err := s.parseToolsFromConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to parse tools from config: %w", err)
	}

	if len(tools) == 0 {
		return nil, fmt.Errorf("no tools configured")
	}

	// Call provider with tools
	toolCalls, err := s.provider.CallTools(ctx, prompt, tools)
	if err != nil {
		s.logger.Errorf("Failed to call tools: %v", err)
		return nil, fmt.Errorf("tool calling failed: %w", err)
	}

	s.logger.Infof("Successfully called %d tools", len(toolCalls))
	return toolCalls, nil
}

// parseToolsFromConfig parses tool definitions from the config file
func (s *ToolService) parseToolsFromConfig() ([]ToolDefinition, error) {
	var tools []ToolDefinition

	// Parse the tool JSON string from config
	toolJSON := s.config.Agents.Tool.Tool
	if toolJSON == "" {
		return tools, nil // No tools configured
	}

	// Parse the JSON structure
	var toolConfig struct {
		Functions []ToolDefinition `json:"functions"`
	}

	if err := json.Unmarshal([]byte(toolJSON), &toolConfig); err != nil {
		return nil, fmt.Errorf("failed to parse tool JSON: %w", err)
	}

	return toolConfig.Functions, nil
}

// GetProviderInfo returns information about the current provider
func (s *ToolService) GetProviderInfo() map[string]interface{} {
	return map[string]interface{}{
		"provider": s.provider.GetProvider(),
		"model":    s.provider.GetModel(),
	}
}
