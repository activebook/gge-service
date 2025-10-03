package ai

import (
	"context"
	"encoding/json"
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

// OpenAIGenProvider implements the GenerationProvider interface for OpenAI
type OpenAIGenProvider struct {
	client *openai.Client
	config config.GenConfig
}

// NewOpenAIGenProvider creates a new OpenAI generation provider
func NewOpenAIGenProvider(cfg config.GenConfig) (*OpenAIGenProvider, error) {
	if cfg.Key == "" {
		return nil, fmt.Errorf("API key is required for OpenAI generation provider")
	}

	var client *openai.Client
	if cfg.BaseURL != "" {
		clientConfig := openai.DefaultConfig(cfg.Key)
		clientConfig.BaseURL = cfg.BaseURL
		client = openai.NewClientWithConfig(clientConfig)
	} else {
		client = openai.NewClient(cfg.Key)
	}

	return &OpenAIGenProvider{
		client: client,
		config: cfg,
	}, nil
}

// GenerateContent generates content using OpenAI's API
func (p *OpenAIGenProvider) GenerateContent(ctx context.Context, req GenerationRequest) (*GenerationResponse, error) {
	// Create chat completion request
	messages := []openai.ChatCompletionMessage{}

	// Add system message if provided
	if req.System != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: req.System,
		})
	} else if p.config.System != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: p.config.System,
		})
	}

	// Add user prompt
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: req.Prompt,
	})

	chatReq := openai.ChatCompletionRequest{
		Model:    p.config.Model,
		Messages: messages,
		Stream:   false, // We'll handle streaming in the SSE handler
	}

	// Call OpenAI API
	resp, err := p.client.CreateChatCompletion(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("failed to generate content with OpenAI: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no content generated from OpenAI")
	}

	content := resp.Choices[0].Message.Content
	if content == "" {
		return nil, fmt.Errorf("empty content returned from OpenAI")
	}

	return &GenerationResponse{
		Content: content,
		Done:    true,
	}, nil
}

// GetModel returns the model name
func (p *OpenAIGenProvider) GetModel() string {
	return p.config.Model
}

// GenerateContentStreaming generates content with streaming callback
func (p *OpenAIGenProvider) GenerateContentStreaming(ctx context.Context, req GenerationRequest, callback func(chunk string, done bool)) error {
	// Create chat completion request
	messages := []openai.ChatCompletionMessage{}

	// Add system message if provided
	if req.System != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: req.System,
		})
	} else if p.config.System != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: p.config.System,
		})
	}

	// Add user prompt
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: req.Prompt,
	})

	chatReq := openai.ChatCompletionRequest{
		Model:       p.config.Model,
		Messages:    messages,
		Temperature: 1.0,
		Stream:      true, // Enable streaming
	}

	// Create streaming chat completion
	stream, err := p.client.CreateChatCompletionStream(ctx, chatReq)
	if err != nil {
		return fmt.Errorf("failed to create streaming chat completion: %w", err)
	}
	defer stream.Close()

	// Process streaming response
	for {
		response, err := stream.Recv()
		if err != nil {
			if err.Error() == "EOF" {
				// Stream ended normally
				break
			}
			return fmt.Errorf("failed to receive streaming response: %w", err)
		}

		if len(response.Choices) == 0 {
			continue
		}

		// Get content chunk
		chunk := response.Choices[0].Delta.Content
		if chunk == "" {
			continue
		}

		// Invoke callback with chunk
		callback(chunk, false)
	}

	// Invoke callback with chunk
	callback("", true)

	return nil
}

// CallTools calls tools using OpenAI's function calling
func (p *OpenAIGenProvider) CallTools(ctx context.Context, prompt string, tools []ToolDefinition) ([]ToolCall, error) {
	// Convert tool definitions to OpenAI format
	var openaiTools []openai.Tool
	for _, tool := range tools {
		openaiTool := openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.Parameters,
			},
		}
		openaiTools = append(openaiTools, openaiTool)
	}

	// Create chat completion request with tools
	messages := []openai.ChatCompletionMessage{
		{
			Role:    openai.ChatMessageRoleSystem,
			Content: p.config.System,
		},
		{
			Role:    openai.ChatMessageRoleUser,
			Content: prompt,
		},
	}

	chatReq := openai.ChatCompletionRequest{
		Model:       p.config.Model,
		Messages:    messages,
		Temperature: 1.0,
		Tools:       openaiTools,
		Stream:      false,
	}

	// Call OpenAI API
	resp, err := p.client.CreateChatCompletion(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("failed to call tools with OpenAI: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no tool call response from OpenAI")
	}

	// Parse tool calls from response
	var toolCalls []ToolCall
	for _, choice := range resp.Choices {
		if choice.Message.ToolCalls != nil {
			for _, toolCall := range choice.Message.ToolCalls {
				// Parse parameters
				var parameters map[string]interface{}
				if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &parameters); err != nil {
					return nil, fmt.Errorf("failed to parse tool call parameters: %w", err)
				}

				toolCalls = append(toolCalls, ToolCall{
					Function:   toolCall.Function.Name,
					Parameters: parameters,
					ID:         toolCall.ID,
				})
			}
		}
	}

	return toolCalls, nil
}

// GetProvider returns the provider name
func (p *OpenAIGenProvider) GetProvider() string {
	return "openai"
}
