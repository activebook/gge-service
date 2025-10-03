package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the main application configuration
type Config struct {
	Server ServerConfig `mapstructure:"server" yaml:"server"`
	Log    LogConfig    `mapstructure:"log" yaml:"log"`
	Agents AgentsConfig `mapstructure:"agents" yaml:"agents"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Endpoint string `mapstructure:"endpoint" yaml:"endpoint"`
	Port     int    `mapstructure:"port" yaml:"port"`
}

// LogConfig holds logging-related configuration
type LogConfig struct {
	File  string `mapstructure:"file" yaml:"file"`
	Level string `mapstructure:"level" yaml:"level"`
}

// AgentsConfig holds AI agents configuration
type AgentsConfig struct {
	Gen       GenConfig       `mapstructure:"gen" yaml:"gen"`
	Tool      ToolConfig      `mapstructure:"tool" yaml:"tool"`
	Embedding EmbeddingConfig `mapstructure:"embedding" yaml:"embedding"`
}

// GenConfig holds text generation AI configuration
type GenConfig struct {
	Key      string `mapstructure:"key" yaml:"key"`
	Model    string `mapstructure:"model" yaml:"model"`
	System   string `mapstructure:"system" yaml:"system"`
	BaseURL  string `mapstructure:"base-url" yaml:"base-url"`
	Provider string `mapstructure:"provider" yaml:"provider"`
}

// ToolConfig holds tool AI configuration
type ToolConfig struct {
	Key      string `mapstructure:"key" yaml:"key"`
	Model    string `mapstructure:"model" yaml:"model"`
	System   string `mapstructure:"system" yaml:"system"`
	BaseURL  string `mapstructure:"base-url" yaml:"base-url"`
	Provider string `mapstructure:"provider" yaml:"provider"`
	Tool     string `mapstructure:"tool" yaml:"tool"`
}

// EmbeddingConfig holds embedding AI configuration
type EmbeddingConfig struct {
	Key        string `mapstructure:"key" yaml:"key"`
	Model      string `mapstructure:"model" yaml:"model"`
	BaseURL    string `mapstructure:"base-url" yaml:"base-url"`
	Provider   string `mapstructure:"provider" yaml:"provider"`
	VectorSize int    `mapstructure:"vector-size" yaml:"vector-size"`
}

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	// Get user data directory for config file
	configDir := getConfigDir()
	configFile := filepath.Join(configDir, "gge.yaml")

	// Initialize viper
	viper.SetConfigFile(configFile)
	viper.SetConfigType("yaml")

	// Set default values
	setDefaults()

	// Enable reading from environment variables
	viper.AutomaticEnv()

	// Try to read config file
	var configErr error
	if err := viper.ReadInConfig(); err != nil {
		// Check if it's a "file not found" error
		if strings.Contains(err.Error(), "no such file") || strings.Contains(err.Error(), "not found") {
			if err := createDefaultConfig(configFile); err != nil {
				return nil, fmt.Errorf("failed to create default config: %w", err)
			}
			// Try reading again
			if configErr = viper.ReadInConfig(); configErr != nil {
				return nil, fmt.Errorf("failed to read config after creation: %w", configErr)
			}
		} else {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// Save saves the current configuration to file
func Save(config *Config) error {
	configDir := getConfigDir()
	configFile := filepath.Join(configDir, "gge.yaml")

	// Ensure config directory exists
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Set all values in Viper before writing
	viper.Set("server.endpoint", config.Server.Endpoint)
	viper.Set("server.port", config.Server.Port)
	viper.Set("log.file", config.Log.File)
	viper.Set("log.level", config.Log.Level)

	// Gen AI settings
	viper.Set("agents.gen.key", config.Agents.Gen.Key)
	viper.Set("agents.gen.model", config.Agents.Gen.Model)
	viper.Set("agents.gen.system", config.Agents.Gen.System)
	viper.Set("agents.gen.base-url", config.Agents.Gen.BaseURL)
	viper.Set("agents.gen.provider", config.Agents.Gen.Provider)

	// Tool AI settings
	viper.Set("agents.tool.key", config.Agents.Tool.Key)
	viper.Set("agents.tool.model", config.Agents.Tool.Model)
	viper.Set("agents.tool.system", config.Agents.Tool.System)
	viper.Set("agents.tool.base-url", config.Agents.Tool.BaseURL)
	viper.Set("agents.tool.provider", config.Agents.Tool.Provider)
	viper.Set("agents.tool.tool", config.Agents.Tool.Tool)

	// Embedding AI settings
	viper.Set("agents.embedding.key", config.Agents.Embedding.Key)
	viper.Set("agents.embedding.model", config.Agents.Embedding.Model)
	viper.Set("agents.embedding.base-url", config.Agents.Embedding.BaseURL)
	viper.Set("agents.embedding.provider", config.Agents.Embedding.Provider)
	viper.Set("agents.embedding.vector-size", config.Agents.Embedding.VectorSize)

	// Set config file path
	viper.SetConfigFile(configFile)

	// Write the configuration file
	if err := viper.WriteConfigAs(configFile); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GetConfigDir returns the appropriate system directory for storing config files
func getConfigDir() string {
	// Use OS-specific user config directory
	configDir, err := os.UserConfigDir()
	if err != nil {
		// Fallback to current directory if UserConfigDir fails
		return "./config"
	}

	// Append application name to the config directory
	return filepath.Join(configDir, "GGE")
}

// setDefaults sets default configuration values
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.endpoint", "localhost")
	viper.SetDefault("server.port", 7777)

	// Log defaults
	viper.SetDefault("log.file", "gge.log")
	viper.SetDefault("log.level", "info")

	// Gen defaults
	viper.SetDefault("agents.gen.key", "")
	viper.SetDefault("agents.gen.model", "gpt-3.5-turbo")
	viper.SetDefault("agents.gen.system", "You are a helpful assistant.")
	viper.SetDefault("agents.gen.base-url", "https://api.openai.com/v1")
	viper.SetDefault("agents.gen.provider", "openai")

	// Tool defaults
	viper.SetDefault("agents.tool.key", "")
	viper.SetDefault("agents.tool.model", "gpt-3.5-turbo")
	viper.SetDefault("agents.tool.system", "You are a helpful assistant.")
	viper.SetDefault("agents.tool.base-url", "https://api.openai.com/v1")
	viper.SetDefault("agents.tool.provider", "openai")
	viper.SetDefault("agents.tool.tool", "")

	// Embedding defaults
	viper.SetDefault("agents.embedding.key", "")
	viper.SetDefault("agents.embedding.model", "text-embedding-3-small")
	viper.SetDefault("agents.embedding.base-url", "https://api.openai.com/v1")
	viper.SetDefault("agents.embedding.provider", "openai")
	viper.SetDefault("agents.embedding.vector-size", 1536)
}

// createDefaultConfig creates a default configuration file
func createDefaultConfig(configFile string) error {
	configDir := filepath.Dir(configFile)

	// Ensure config directory exists
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Create default configuration
	defaultConfig := `server:
  endpoint: "localhost"
  port: 7777
log:
  file: "gge.log"
  level: "info"
agents:
  gen:
    key: ""
    model: "gpt-3.5-turbo"
    system: "You are a helpful assistant."
    base-url: "https://api.openai.com/v1"
    provider: "openai"
  tool:
    key: ""
    model: "gpt-3.5-turbo"
    system: "You are a helpful assistant."
    base-url: "https://api.openai.com/v1"
    provider: "openai"
    tool: ""
  embedding:
    key: ""
    model: "text-embedding-3-small"
    base-url: "https://api.openai.com/v1"
    provider: "openai"
    vector-size: 1536
`

	// Write default config to file
	if err := os.WriteFile(configFile, []byte(defaultConfig), 0644); err != nil {
		return fmt.Errorf("failed to write default config file: %w", err)
	}

	return nil
}

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	// Validate server config
	if config.Server.Port <= 0 || config.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", config.Server.Port)
	}

	// Validate log level
	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLogLevels[config.Log.Level] {
		return fmt.Errorf("invalid log level: %s", config.Log.Level)
	}

	// Validate providers
	validProviders := map[string]bool{
		"openai": true,
		"google": true,
	}
	if !validProviders[config.Agents.Gen.Provider] {
		return fmt.Errorf("invalid gen provider: %s", config.Agents.Gen.Provider)
	}
	if !validProviders[config.Agents.Tool.Provider] {
		return fmt.Errorf("invalid tool provider: %s", config.Agents.Tool.Provider)
	}
	if !validProviders[config.Agents.Embedding.Provider] {
		return fmt.Errorf("invalid embedding provider: %s", config.Agents.Embedding.Provider)
	}

	// Validate vector size (common embedding dimensions)
	validVectorSizes := map[int]bool{
		768:  true, // BERT base, text-embedding-ada-002
		1536: true, // text-embedding-3-small
		2048: true, // Custom models
		4096: true, // Large models
	}
	if !validVectorSizes[config.Agents.Embedding.VectorSize] {
		return fmt.Errorf("invalid vector size: %d (supported: 768, 1536, 2048, 4096)", config.Agents.Embedding.VectorSize)
	}

	return nil
}
