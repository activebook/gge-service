package ai

import (
	"context"
	"fmt"

	"github.com/gge-service/internal/config"
	"google.golang.org/genai"
)

// Helper function to convert OpenAI-style parameters to Google GenAI schema
func convertToGeminiSchema(params map[string]interface{}) *genai.Schema {
	properties := make(map[string]*genai.Schema)

	// Extract properties from the parameters
	if props, ok := params["properties"].(map[string]interface{}); ok {
		for key, value := range props {
			if propMap, ok := value.(map[string]interface{}); ok {
				properties[key] = convertPropertySchema(propMap)
			}
		}
	}

	// Handle required fields
	var required []string
	if req, ok := params["required"].([]interface{}); ok {
		for _, r := range req {
			if s, ok := r.(string); ok {
				required = append(required, s)
			}
		}
	}

	return &genai.Schema{
		Type:       genai.TypeObject,
		Properties: properties,
		Required:   required,
	}
}

// Helper function to convert a single property schema
func convertPropertySchema(propMap map[string]interface{}) *genai.Schema {
	schema := &genai.Schema{}

	// Handle type conversion
	if typeVal, ok := propMap["type"].(string); ok {
		switch typeVal {
		case "string":
			schema.Type = genai.TypeString
		case "integer":
			schema.Type = genai.TypeInteger
		case "boolean":
			schema.Type = genai.TypeBoolean
		case "array":
			schema.Type = genai.TypeArray
		case "object":
			schema.Type = genai.TypeObject
		default:
			schema.Type = genai.TypeString // Default fallback
		}
	}

	// Handle description
	if descVal, ok := propMap["description"].(string); ok {
		schema.Description = descVal
	}

	// Handle default value
	if defaultVal, ok := propMap["default"]; ok {
		schema.Default = defaultVal
	}

	// Handle enum values
	if enumVal, ok := propMap["enum"]; ok {
		if enumSlice, ok := enumVal.([]interface{}); ok {
			var enumStrs []string
			for _, e := range enumSlice {
				if str, ok := e.(string); ok {
					enumStrs = append(enumStrs, str)
				}
			}
			schema.Enum = enumStrs
		} else if enumStrSlice, ok := enumVal.([]string); ok {
			schema.Enum = enumStrSlice
		}
	}

	// Handle array items
	if itemsVal, ok := propMap["items"]; ok {
		if itemsMap, ok := itemsVal.(map[string]interface{}); ok {
			schema.Items = convertPropertySchema(itemsMap)
		}
	}

	return schema
}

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

// GoogleGenProvider implements the GenerationProvider interface for Google GenAI
type GoogleGenProvider struct {
	client *genai.Client
	config config.GenConfig
}

// NewGoogleGenProvider creates a new Google GenAI generation provider
func NewGoogleGenProvider(cfg config.GenConfig) (*GoogleGenProvider, error) {
	if cfg.Key == "" {
		return nil, fmt.Errorf("API key is required for Google generation provider")
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: cfg.Key,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Google GenAI client: %w", err)
	}

	return &GoogleGenProvider{
		client: client,
		config: cfg,
	}, nil
}

// GenerateContent generates content using Google GenAI's streaming API
func (p *GoogleGenProvider) GenerateContent(ctx context.Context, req GenerationRequest) (*GenerationResponse, error) {
	// Create content for generation
	contents := []*genai.Content{}

	// Add user prompt
	contents = append(contents, genai.NewContentFromText(req.Prompt, genai.RoleUser))

	// --- Model Configuration ---
	model := p.config.Model

	// --- Set the Generation Configuration (including Temperature) ---
	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: p.config.System}}},
		Temperature:       genai.Ptr(float32(1.0)), // Default temperature
	}

	// Use streaming API for real-time content generation
	iter := p.client.Models.GenerateContentStream(ctx, model, contents, config)

	var fullContent string
	for resp, err := range iter {
		if err != nil {
			return nil, fmt.Errorf("failed to get streaming response from Google GenAI: %w", err)
		}

		if resp == nil || len(resp.Candidates) == 0 {
			break
		}

		// Extract content from current chunk
		if len(resp.Candidates[0].Content.Parts) > 0 {
			chunk := fmt.Sprintf("%v", resp.Candidates[0].Content.Parts[0])
			fullContent += chunk
		}

		// Check if this is the final chunk
		if resp.Candidates[0].FinishReason != "" {
			break
		}
	}

	if fullContent == "" {
		return nil, fmt.Errorf("empty content returned from Google GenAI")
	}

	return &GenerationResponse{
		Content: fullContent,
		Done:    true,
	}, nil
}

// GetModel returns the model name
func (p *GoogleGenProvider) GetModel() string {
	return p.config.Model
}

// GenerateContentStreaming generates content with streaming callback
func (p *GoogleGenProvider) GenerateContentStreaming(ctx context.Context, req GenerationRequest, callback func(chunk string, done bool)) error {
	// Create content for generation
	contents := []*genai.Content{}

	// Add system message if provided
	if req.System != "" {
		contents = append(contents, genai.NewContentFromText(req.System, genai.RoleModel))
	} else if p.config.System != "" {
		contents = append(contents, genai.NewContentFromText(p.config.System, genai.RoleModel))
	}

	// Add user prompt
	contents = append(contents, genai.NewContentFromText(req.Prompt, genai.RoleUser))

	// Set default model if not specified
	model := p.config.Model

	// Set the Generation Configuration (including Temperature)
	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: p.config.System}}},
		Temperature:       genai.Ptr(float32(1.0)), // Default temperature
	}

	// Use streaming API for real-time content generation
	iter := p.client.Models.GenerateContentStream(ctx, model, contents, config)

	for resp, err := range iter {
		if err != nil {
			return fmt.Errorf("failed to get streaming response from Google GenAI: %w", err)
		}

		if resp == nil || len(resp.Candidates) == 0 {
			break
		}

		// Extract content from current chunk
		if len(resp.Candidates[0].Content.Parts) > 0 {
			for _, part := range resp.Candidates[0].Content.Parts {
				if part.Text != "" {
					// Call callback with chunk
					callback(part.Text, false)
				}
			}
		}
	}

	// Call callback when done
	callback("", true)

	return nil
}

// CallTools calls tools using Google GenAI's function calling
func (p *GoogleGenProvider) CallTools(ctx context.Context, prompt string, tools []ToolDefinition) ([]ToolCall, error) {
	// Convert all tool definitions to function declarations
	var funcs []*genai.FunctionDeclaration
	for _, tool := range tools {
		funcDecl := &genai.FunctionDeclaration{
			Name:        tool.Name,
			Description: tool.Description,
			Parameters:  convertToGeminiSchema(tool.Parameters),
		}
		funcs = append(funcs, funcDecl)
	}

	// Create single tool containing all functions
	googleTool := &genai.Tool{
		FunctionDeclarations: funcs,
	}

	// Create content for tool calling
	contents := []*genai.Content{
		genai.NewContentFromText(prompt, genai.RoleUser),
	}

	// Set default model if not specified
	model := p.config.Model

	// Configure for tool calling
	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: p.config.System}}},
		Temperature:       genai.Ptr(float32(1.0)),
		Tools:             []*genai.Tool{googleTool}, // Single tool with all functions
	}

	// Call Google GenAI API
	result, err := p.client.Models.GenerateContent(ctx, model, contents, config)
	if err != nil {
		return nil, fmt.Errorf("failed to call tools with Google GenAI: %w", err)
	}

	if result == nil || len(result.Candidates) == 0 {
		return nil, fmt.Errorf("no tool call response from Google GenAI")
	}

	// Parse tool calls from response
	var toolCalls []ToolCall
	for _, candidate := range result.Candidates {
		if candidate.Content != nil && candidate.Content.Parts != nil {
			for _, part := range candidate.Content.Parts {
				// Check if this part contains function calls
				if part.FunctionCall != nil {
					toolCalls = append(toolCalls, ToolCall{
						Function:   part.FunctionCall.Name,
						Parameters: part.FunctionCall.Args,
					})
				}
			}
		}
	}

	return toolCalls, nil
}

// GetProvider returns the provider name
func (p *GoogleGenProvider) GetProvider() string {
	return "google"
}
