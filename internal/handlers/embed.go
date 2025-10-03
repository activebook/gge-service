package handlers

import (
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
	Text      string    `json:"text"`
	Embedding []float32 `json:"embedding"`
	Tokens    int       `json:"tokens,omitempty"`
	Model     string    `json:"model"`
	Provider  string    `json:"provider"`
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

// GenerateEmbedding handles POST /api/v1/embed
// @Summary Generate embeddings for given text
// @Description Generate embeddings using the configured AI provider
// @Tags embeddings
// @Accept json
// @Produce json
// @Param request body EmbeddingRequest true "Embedding request"
// @Success 200 {object} EmbeddingResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/embed [post]
func (h *EmbeddingHandler) GenerateEmbedding(c *gin.Context) {
	var req EmbeddingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"message": err.Error(),
		})
		return
	}

	if req.Text == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Text is required",
			"message": "Please provide text to generate embeddings for",
		})
		return
	}

	// Generate embedding using the AI service
	result, err := h.embeddingService.GenerateEmbedding(c.Request.Context(), req.Text)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to generate embedding",
			"message": err.Error(),
		})
		return
	}

	// Return successful response
	c.JSON(http.StatusOK, EmbeddingResponse{
		Text:      result.Text,
		Embedding: result.Embedding,
	})
}
