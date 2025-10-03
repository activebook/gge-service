package handlers

import (
	"net/http"

	"github.com/gge-service/internal/config"
	"github.com/gin-gonic/gin"
)

// ConfigHandler handles configuration-related API endpoints
type ConfigHandler struct{}

// NewConfigHandler creates a new configuration handler
func NewConfigHandler() *ConfigHandler {
	return &ConfigHandler{}
}

// UpdateGenConfig handles POST /api/v1/config/gen
func (h *ConfigHandler) UpdateGenConfig(c *gin.Context) {
	var genConfig struct {
		APIKey       string `json:"api-key" binding:"required"`
		Model        string `json:"model" binding:"required"`
		SystemPrompt string `json:"system-prompt" binding:"required"`
		BaseURL      string `json:"base-url" binding:"required"`
		Provider     string `json:"provider" binding:"required"`
	}

	// Bind JSON request body
	if err := c.ShouldBindJSON(&genConfig); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
		return
	}

	// Validate provider
	if genConfig.Provider != "openai" && genConfig.Provider != "google" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid provider",
			"message": "Provider must be 'openai' or 'google'",
		})
		return
	}

	// Load current configuration
	cfg, err := config.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to load configuration",
			"message": err.Error(),
		})
		return
	}

	// Update generation configuration
	cfg.Agents.Gen.Key = genConfig.APIKey
	cfg.Agents.Gen.Model = genConfig.Model
	cfg.Agents.Gen.System = genConfig.SystemPrompt
	cfg.Agents.Gen.BaseURL = genConfig.BaseURL
	cfg.Agents.Gen.Provider = genConfig.Provider

	// Save configuration
	if err := config.Save(cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to save configuration",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Generation AI configuration updated successfully",
		"config": gin.H{
			"model":    cfg.Agents.Gen.Model,
			"provider": cfg.Agents.Gen.Provider,
			"base-url": cfg.Agents.Gen.BaseURL,
		},
	})
}

// UpdateToolConfig handles POST /api/v1/config/tool
func (h *ConfigHandler) UpdateToolConfig(c *gin.Context) {
	var toolConfig struct {
		APIKey       string `json:"api-key" binding:"required"`
		Model        string `json:"model" binding:"required"`
		SystemPrompt string `json:"system-prompt" binding:"required"`
		Tool         string `json:"tool" binding:"required"`
		BaseURL      string `json:"base-url" binding:"required"`
		Provider     string `json:"provider" binding:"required"`
	}

	// Bind JSON request body
	if err := c.ShouldBindJSON(&toolConfig); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
		return
	}

	// Validate provider
	if toolConfig.Provider != "openai" && toolConfig.Provider != "google" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid provider",
			"message": "Provider must be 'openai' or 'google'",
		})
		return
	}

	// Load current configuration
	cfg, err := config.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to load configuration",
			"message": err.Error(),
		})
		return
	}

	// Update tool configuration
	cfg.Agents.Tool.Key = toolConfig.APIKey
	cfg.Agents.Tool.Model = toolConfig.Model
	cfg.Agents.Tool.System = toolConfig.SystemPrompt
	cfg.Agents.Tool.Tool = toolConfig.Tool
	cfg.Agents.Tool.BaseURL = toolConfig.BaseURL
	cfg.Agents.Tool.Provider = toolConfig.Provider

	// Save configuration
	if err := config.Save(cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to save configuration",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Generation AI configuration updated successfully",
		"config": gin.H{
			"model":    cfg.Agents.Gen.Model,
			"provider": cfg.Agents.Gen.Provider,
			"base-url": cfg.Agents.Gen.BaseURL,
		},
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Tool AI configuration updated successfully",
		"config": gin.H{
			"model":         cfg.Agents.Tool.Model,
			"provider":      cfg.Agents.Tool.Provider,
			"base-url":      cfg.Agents.Tool.BaseURL,
			"system-prompt": cfg.Agents.Tool.System,
			"tool":          cfg.Agents.Tool.Tool,
		},
	})
}

// UpdateEmbedConfig handles POST /api/v1/config/embed
func (h *ConfigHandler) UpdateEmbedConfig(c *gin.Context) {
	var embedConfig struct {
		APIKey     string `json:"api-key" binding:"required"`
		Model      string `json:"model" binding:"required"`
		BaseURL    string `json:"base-url" binding:"required"`
		Provider   string `json:"provider" binding:"required"`
		VectorSize int    `json:"vector-size" binding:"required"`
	}

	// Bind JSON request body
	if err := c.ShouldBindJSON(&embedConfig); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
		return
	}

	// Validate provider
	if embedConfig.Provider != "openai" && embedConfig.Provider != "google" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid provider",
			"message": "Provider must be 'openai' or 'google'",
		})
		return
	}

	// Validate vector size
	validVectorSizes := map[int]bool{
		768:  true, // BERT base, text-embedding-ada-002
		1536: true, // text-embedding-3-small
		2048: true, // Custom models
		4096: true, // Large models
	}
	if !validVectorSizes[embedConfig.VectorSize] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid vector size",
			"message": "Vector size must be one of: 768, 1536, 2048, 4096",
		})
		return
	}

	// Load current configuration
	cfg, err := config.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to load configuration",
			"message": err.Error(),
		})
		return
	}

	// Update embedding configuration
	cfg.Agents.Embedding.Key = embedConfig.APIKey
	cfg.Agents.Embedding.Model = embedConfig.Model
	cfg.Agents.Embedding.BaseURL = embedConfig.BaseURL
	cfg.Agents.Embedding.Provider = embedConfig.Provider
	cfg.Agents.Embedding.VectorSize = embedConfig.VectorSize

	// Save configuration
	if err := config.Save(cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to save configuration",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Embedding AI configuration updated successfully",
		"config": gin.H{
			"model":       cfg.Agents.Embedding.Model,
			"provider":    cfg.Agents.Embedding.Provider,
			"base-url":    cfg.Agents.Embedding.BaseURL,
			"vector-size": cfg.Agents.Embedding.VectorSize,
		},
	})
}
