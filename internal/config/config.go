package config

import (
	"fmt"
	"os"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	APIKey          string  `mapstructure:"api_key" yaml:"api_key"`
	Model           string  `mapstructure:"model" yaml:"model"`
	Timeout         int     `mapstructure:"timeout" yaml:"timeout"`
	Temperature     float64 `mapstructure:"temperature" yaml:"temperature"`
	MaxTokens       int     `mapstructure:"max_tokens" yaml:"max_tokens"`
	OutputFormat    string  `mapstructure:"output" yaml:"output"`
	Debug           bool    `mapstructure:"debug" yaml:"debug"`
	
	// API-specific options
	SearchMode      string `mapstructure:"search_mode" yaml:"search_mode"`
	TopP            float64 `mapstructure:"top_p" yaml:"top_p"`
	TopK            int     `mapstructure:"top_k" yaml:"top_k"`
	Stream          bool    `mapstructure:"stream" yaml:"stream"`
	ReturnImages    bool    `mapstructure:"return_images" yaml:"return_images"`
	ReturnRelated   bool    `mapstructure:"return_related" yaml:"return_related"`
}

func Load() (*Config, error) {
	// Load .env file if it exists (for development)
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			return nil, fmt.Errorf("error loading .env file: %w", err)
		}
	}
	
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	
	// Validate required fields
	if config.APIKey == "" {
		return nil, fmt.Errorf("API key is required (use --api-key flag or PERPLEXITY_API_KEY env var)")
	}
	
	return &config, nil
}