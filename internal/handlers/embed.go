package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gge-service/internal/ai"
	"github.com/gge-service/internal/config"
	"github.com/gge-service/pkg/logger"
	"github.com/gin-gonic/gin"
)

// EmbeddingRequest represents the request payload for embedding generation
type EmbeddingRequest struct {
	Text string `json:"text" binding:"required"`
}

// EmbeddingResponse represents the response payload for embedding generation
type EmbeddingResponse struct {
	Status    string    `json:"status,omitempty"`
	Text      string    `json:"text"`
	Embedding []float32 `json:"embedding"`
}
type EmbeddingError struct {
	Status  string `json:"status,omitempty"`
	Message string `json:"message,omitempty"`
}

// EmbeddingHandler handles embedding-related HTTP requests
type EmbeddingHandler struct {
	embeddingService *ai.EmbeddingService
	config           *config.Config
}

// NewEmbeddingHandler creates a new embedding handler
func NewEmbeddingHandler() (*EmbeddingHandler, error) {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	// Create logger
	log, err := logger.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create logger: %w", err)
	}

	// Create embedding service
	embeddingService, err := ai.NewEmbeddingService(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create embedding service: %w", err)
	}

	return &EmbeddingHandler{
		embeddingService: embeddingService,
		config:           cfg,
	}, nil
}

// GenerateEmbedding handles GET /api/v1/sse/embed with Server-Sent Events
// @Summary Generate embeddings for given text with real-time SSE updates
// @Description Generate embeddings using the configured AI provider with SSE streaming
// @Tags embeddings
// @Accept json
// @Produce text/event-stream
// @Param text query string true "Text to generate embeddings for"
// @Success 200 {object} SSEEmbeddingResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/sse/embed [get]
func (h *EmbeddingHandler) GenerateEmbedding(c *gin.Context) {
	// Get text from query parameter for SSE
	text := c.Query("text")
	if text == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Text parameter is required",
			"message": "Please provide text as query parameter: ?text=your text here",
		})
		return
	}

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Cache-Control")

	// Generate embedding using the AI service
	result, err := h.embeddingService.GenerateEmbedding(c.Request.Context(), text)
	if err != nil {
		// Send error event
		errorEvent := EmbeddingError{
			Status:  "error",
			Message: fmt.Sprintf("Failed to generate embedding: %v", err),
		}
		sendSSEEvent(c, "message", errorEvent)
		c.Writer.Flush()
		return
	}

	// Send completion event with final result
	completionEvent := EmbeddingResponse{
		Status:    "completed",
		Text:      result.Text,
		Embedding: result.Embedding,
	}
	sendSSEEvent(c, "message", completionEvent)
	c.Writer.Flush()
}

// sendSSEEvent sends a Server-Sent Event
func sendSSEEvent(c *gin.Context, eventType string, data interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		fmt.Fprintf(c.Writer, "event: %s\n", eventType)
		fmt.Fprintf(c.Writer, "data: %s\n\n", fmt.Sprintf("Error marshaling data: %v", err))
		return
	}

	fmt.Fprintf(c.Writer, "event: %s\n", eventType)
	fmt.Fprintf(c.Writer, "data: %s\n\n", jsonData)
}
