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

// GenRequest represents the request payload for content generation
type GenRequest struct {
	Prompt string `json:"prompt" binding:"required"`
	System string `json:"system,omitempty"`
}

// GenResponse represents the response payload for content generation
type GenResponse struct {
	Status  string `json:"status,omitempty"`
	Content string `json:"content"`
	Done    bool   `json:"done"`
}

// GenError represents an error response for SSE
type GenError struct {
	Status  string `json:"status,omitempty"`
	Message string `json:"message,omitempty"`
}

// GenHandler handles content generation-related HTTP requests
type GenHandler struct {
	genService *ai.GenService
	config     *config.Config
}

// NewGenHandler creates a new generation handler
func NewGenHandler() (*GenHandler, error) {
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

	// Create generation service
	genService, err := ai.NewGenService(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create generation service: %w", err)
	}

	return &GenHandler{
		genService: genService,
		config:     cfg,
	}, nil
}

// GenerateContentSSE handles GET /api/v1/sse/gen with Server-Sent Events
// @Summary Generate content for given prompt with real-time SSE updates
// @Description Generate content using the configured AI provider with SSE streaming
// @Tags generation
// @Accept json
// @Produce text/event-stream
// @Param prompt query string true "Prompt text to generate content for"
// @Param system query string false "System message to set context"
// @Success 200 {object} GenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/sse/gen [get]
func (h *GenHandler) GenerateContentSSE(c *gin.Context) {
	// Get prompt from query parameter for SSE
	prompt := c.Query("prompt")
	if prompt == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Prompt parameter is required",
			"message": "Please provide prompt as query parameter: ?prompt=your prompt here",
		})
		return
	}

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Cache-Control")

	// Create streaming callback for SSE
	callback := func(chunk string, done bool) {
		if done {
			// Send completion event
			completionEvent := GenResponse{
				Status:  "completed",
				Content: chunk,
				Done:    true,
			}
			sendGenSSEEvent(c, completionEvent)
		} else {
			// Send chunk event
			chunkEvent := GenResponse{
				Status:  "streaming",
				Content: chunk,
				Done:    false,
			}
			sendGenSSEEvent(c, chunkEvent)
		}
		c.Writer.Flush()
	}

	// Generate streaming content
	err := h.genService.GenerateContentStreaming(c.Request.Context(), prompt, callback)
	if err != nil {
		// Send error event
		errorEvent := GenError{
			Status:  "error",
			Message: fmt.Sprintf("Failed to generate content: %v", err),
		}
		sendGenSSEEvent(c, errorEvent)
		c.Writer.Flush()
		return
	}
}

// sendGenSSEEvent sends a Server-Sent Event for generation
func sendGenSSEEvent(c *gin.Context, data interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		// fmt.Fprintf(c.Writer, "event: %s\n", "message")
		fmt.Fprintf(c.Writer, "data: %s\n\n", fmt.Sprintf("Error marshaling data: %v", err))
		return
	}

	/*
	 * The event "message" is a special case, as it will capture events _without_ an
	 * event field, as well as events that have the specific type `event: message`.
	 * It will not trigger on any other event type.
	 */
	// fmt.Fprintf(c.Writer, "event: %s\n", "message")
	fmt.Fprintf(c.Writer, "data: %s\n\n", jsonData)
}
