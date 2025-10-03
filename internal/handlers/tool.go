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

// ToolFunction represents a function definition for tool calling
type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// ToolCall represents a tool call from the LLM
type ToolCall struct {
	Function   string                 `json:"function"`
	Parameters map[string]interface{} `json:"parameters"`
	ID         string                 `json:"id,omitempty"`
}

// ToolResponse represents the response for tool calling
type ToolResponse struct {
	Status    string     `json:"status"`
	ToolCalls []ToolCall `json:"tool_calls"`
}

// ToolError represents an error response for SSE
type ToolError struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// ToolHandler handles tool calling HTTP requests
type ToolHandler struct {
	toolService *ai.ToolService
	config      *config.Config
}

// NewToolHandler creates a new tool handler
func NewToolHandler() (*ToolHandler, error) {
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

	// Create tool service
	toolService, err := ai.NewToolService(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create tool service: %w", err)
	}

	return &ToolHandler{
		toolService: toolService,
		config:      cfg,
	}, nil
}

// CallToolsSSE handles GET /api/v1/sse/tool with Server-Sent Events
// @Summary Call tools based on user prompt with real-time SSE updates
// @Description Use LLM with tool calling to execute functions based on user prompt
// @Tags tools
// @Accept json
// @Produce text/event-stream
// @Param prompt query string true "Prompt text to determine which tools to call"
// @Success 200 {object} ToolResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/sse/tool [get]
func (h *ToolHandler) CallToolsSSE(c *gin.Context) {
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

	// Get tool calls from the AI service
	toolCalls, err := h.toolService.CallTools(c.Request.Context(), prompt)
	if err != nil {
		// Send error event
		errorEvent := ToolError{
			Status:  "error",
			Message: fmt.Sprintf("Failed to call tools: %v", err),
		}
		sendToolSSEEvent(c, errorEvent)
		c.Writer.Flush()
		return
	}

	// Send tool call events
	for _, toolCall := range toolCalls {
		toolResponse := ToolResponse{
			Status: "tool_call",
			ToolCalls: []ToolCall{{
				Function:   toolCall.Function,
				Parameters: toolCall.Parameters,
				ID:         toolCall.ID,
			}},
		}
		sendToolSSEEvent(c, toolResponse)
		c.Writer.Flush()
	}

	// Send completion event
	sendToolSSEEvent(c, ToolResponse{
		Status: "completed",
	})
	c.Writer.Flush()
}

// sendToolSSEEvent sends a Server-Sent Event for tool calling
func sendToolSSEEvent(c *gin.Context, data interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		// fmt.Fprintf(c.Writer, "event: %s\n", eventType)
		fmt.Fprintf(c.Writer, "data: %s\n\n", fmt.Sprintf("Error marshaling data: %v", err))
		return
	}

	// fmt.Fprintf(c.Writer, "event: %s\n", eventType)
	fmt.Fprintf(c.Writer, "data: %s\n\n", jsonData)
}
