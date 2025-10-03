package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gge-service/internal/config"
	"github.com/gge-service/internal/handlers"
	"github.com/gge-service/pkg/logger"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize custom logger
	customLogger, err := logger.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer customLogger.Close()

	// Set Gin mode based on log level
	if cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin router
	router := gin.New()

	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())

	// Initialize routes
	setupRoutes(router)

	// Create HTTP server with port fallback logic
	addr, actualPort, err := startServerWithFallback(cfg, router, customLogger)
	if err != nil {
		customLogger.Fatalf("Failed to start server after retries: %v", err)
	}

	// Update config with actual port if it changed
	if actualPort != cfg.Server.Port {
		cfg.Server.Port = actualPort
		customLogger.Infof("Using port %d (configured port %d was in use)", actualPort, cfg.Server.Port)
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		customLogger.Infof("GGE Service is running on http://%s", addr)
		customLogger.Infof("API Documentation available at: http://%s/api/v1", addr)
		customLogger.Infof("Health check available at: http://%s/health", addr)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			customLogger.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	customLogger.Info("Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		customLogger.Fatalf("Server forced to shutdown: %v", err)
	}

	customLogger.Info("Server exited")
}

// startServerWithFallback attempts to start the server with port fallback logic
func startServerWithFallback(cfg *config.Config, router *gin.Engine, logger *logger.Logger) (string, int, error) {
	endpoint := cfg.Server.Endpoint
	startPort := cfg.Server.Port
	maxRetries := 3

	var lastErr error

	// Try to bind to the port, with fallback logic
	for attempt := 0; attempt < maxRetries; attempt++ {
		port := startPort + attempt
		addr := fmt.Sprintf("%s:%d", endpoint, port)

		logger.Infof("Attempting to start server on %s (attempt %d/%d)", addr, attempt+1, maxRetries)

		// Try to create a test listener to check if port is available
		testListener, err := net.Listen("tcp", addr)
		if err != nil {
			logger.Infof("Port %d is in use, trying next port...", port)
			lastErr = err
			continue
		}

		// Port is available, close test listener
		testListener.Close()

		logger.Infof("Successfully bound to port %d", port)
		return addr, port, nil
	}

	// All attempts failed
	return "", 0, fmt.Errorf("failed to bind to any port after %d attempts (starting from %d): %w",
		maxRetries, startPort, lastErr)
}

// corsMiddleware adds CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// setupRoutes configures all API routes
func setupRoutes(router *gin.Engine) {
	// Initialize handlers
	configHandler := handlers.NewConfigHandler()
	genHandler, err := handlers.NewGenHandler()
	if err != nil {
		log.Fatalf("Failed to initialize generation handler: %v", err)
	}

	// Initialize embedding handler
	embedHandler, err := handlers.NewEmbeddingHandler()
	if err != nil {
		log.Fatalf("Failed to initialize embedding handler: %v", err)
	}

	// Initialize tool handler
	toolHandler, err := handlers.NewToolHandler()
	if err != nil {
		log.Fatalf("Failed to initialize tool handler: %v", err)
	}

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Configuration routes
		configRoutes := v1.Group("/config")
		{
			configRoutes.POST("/gen", configHandler.UpdateGenConfig)
			configRoutes.POST("/tool", configHandler.UpdateToolConfig)
			configRoutes.POST("/embed", configHandler.UpdateEmbedConfig)
		}

		// Note routes
		noteRoutes := v1.Group("/notes")
		{
			noteRoutes.POST("", createNote)      // Create/Update note
			noteRoutes.GET("", getNote)          // Get note by title
			noteRoutes.DELETE("", deleteNote)    // Delete note
			noteRoutes.GET("/titles", listNotes) // List all note titles
		}

		// Search routes
		searchRoutes := v1.Group("/search")
		{
			searchRoutes.GET("", searchByTitle)             // Search by title
			searchRoutes.GET("/semantic", searchSemantic)   // Semantic search
			searchRoutes.GET("/category", searchByCategory) // Search by content key
		}

		// SSE routes for real-time updates
		sseRoutes := v1.Group("/sse")
		{
			sseRoutes.GET("/gen", genHandler.GenerateContentSSE)    // Generate content with SSE
			sseRoutes.GET("/tool", toolHandler.CallToolsSSE)        // Use tool with SSE
			sseRoutes.GET("/embed", embedHandler.GenerateEmbedding) // Generate embeddings with SSE
		}
	}

	// Health check
	router.GET("/health", healthCheck)
}

// Note management handlers
func createNote(c *gin.Context) {
	// TODO: Implement note creation/update
	// Should handle:
	// - Storing note in BadgerDB
	// - Generating embeddings for note content
	// - Storing embeddings in Milvus Lite
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "Note creation/update - TODO",
	})
}

func getNote(c *gin.Context) {
	// TODO: Implement note retrieval from BadgerDB
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "Note retrieval - TODO",
	})
}

func deleteNote(c *gin.Context) {
	// TODO: Implement note deletion from both BadgerDB and Milvus Lite
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "Note deletion - TODO",
	})
}

func listNotes(c *gin.Context) {
	// TODO: Implement note listing with pagination
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "Note listing - TODO",
	})
}

// Search handlers
func searchByTitle(c *gin.Context) {
	// TODO: Implement title-based search with fuzzy matching
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "Title search - TODO",
	})
}

func searchSemantic(c *gin.Context) {
	// TODO: Implement semantic search using embeddings
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "Semantic search - TODO",
	})
}

func searchByCategory(c *gin.Context) {
	// TODO: Implement content key search using JSON queries
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "Category search - TODO",
	})
}

// SSE handlers for real-time updates
func sseGenerate(c *gin.Context) {
	// TODO: Implement SSE for content generation
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "SSE content generation - TODO",
	})
}

func sseTool(c *gin.Context) {
	// TODO: Implement SSE for tool usage
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "SSE tool usage - TODO",
	})
}

func sseEmbed(c *gin.Context) {
	// TODO: Implement SSE for embedding generation
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "Not implemented yet",
		"message": "SSE embedding generation - TODO",
	})
}

// Health check handler
func healthCheck(c *gin.Context) {
	// TODO: Implement proper health checks for all dependencies
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"service":   "gge-service",
		"timestamp": time.Now().Unix(),
	})
}
