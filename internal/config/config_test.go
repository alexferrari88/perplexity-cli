package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Load(t *testing.T) {
	tests := []struct {
		name        string
		configFile  string
		envVars     map[string]string
		wantConfig  *Config
		wantErr     bool
		errorMsg    string
	}{
		{
			name: "with api key",
			envVars: map[string]string{
				"PERPLEXITY_API_KEY": "test-key",
			},
			wantConfig: &Config{
				APIKey:       "test-key",
				Model:        "sonar", // default
				Timeout:      30,      // default
				Temperature:  0.2,     // default
				OutputFormat: "text",  // default
			},
			wantErr: false,
		},
		{
			name:     "missing api key",
			wantErr:  true,
			errorMsg: "API key is required",
		},
		{
			name: "with config file",
			configFile: `
api_key: file-key
model: sonar-pro
temperature: 0.5
timeout: 60
`,
			wantConfig: &Config{
				APIKey:      "file-key",
				Model:       "sonar-pro",
				Timeout:     60,
				Temperature: 0.5,
			},
			wantErr: false,
		},
		{
			name: "env vars override config file",
			configFile: `
api_key: file-key
model: sonar
temperature: 0.2
timeout: 25
`,
			envVars: map[string]string{
				"PERPLEXITY_API_KEY": "env-key",
				"PERPLEXITY_MODEL":   "sonar-pro",
			},
			wantConfig: &Config{
				APIKey:      "env-key",
				Model:       "sonar-pro",
				Timeout:     25,        // from config file
				Temperature: 0.2,       // from config file
			},
			wantErr: false,
		},
		{
			name: "complete config",
			envVars: map[string]string{
				"PERPLEXITY_API_KEY": "complete-key",
			},
			configFile: `
model: sonar-deep-research
timeout: 45
temperature: 0.8
max_tokens: 2000
output: json
debug: true
search_mode: academic
top_p: 0.9
top_k: 40
stream: true
return_images: true
return_related: true
`,
			wantConfig: &Config{
				APIKey:        "complete-key",
				Model:         "sonar-deep-research",
				Timeout:       45,
				Temperature:   0.8,
				MaxTokens:     2000,
				OutputFormat:  "json",
				Debug:         true,
				SearchMode:    "academic",
				TopP:          0.9,
				TopK:          40,
				Stream:        true,
				ReturnImages:  true,
				ReturnRelated: true,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up environment from any previous tests
			for _, envVar := range []string{"PERPLEXITY_API_KEY", "PERPLEXITY_MODEL", "PERPLEXITY_TIMEOUT", "PERPLEXITY_TEMPERATURE"} {
				os.Unsetenv(envVar)
			}
			
			// Reset viper
			viper.Reset()

			// Set defaults (matching what root.go does)
			viper.SetDefault("model", "sonar")
			viper.SetDefault("timeout", 30)
			viper.SetDefault("temperature", 0.2)
			viper.SetDefault("max_tokens", 1000)
			viper.SetDefault("output", "text")

			// Configure viper for environment variables
			viper.SetEnvPrefix("PERPLEXITY")
			viper.AutomaticEnv()
			
			// Bind environment variables to viper keys
			viper.BindEnv("api_key", "PERPLEXITY_API_KEY")
			viper.BindEnv("model", "PERPLEXITY_MODEL")
			viper.BindEnv("timeout", "PERPLEXITY_TIMEOUT")
			viper.BindEnv("temperature", "PERPLEXITY_TEMPERATURE")
			viper.BindEnv("max_tokens", "PERPLEXITY_MAX_TOKENS")
			viper.BindEnv("output", "PERPLEXITY_OUTPUT")

			// Set environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
				defer os.Unsetenv(key)
			}

			// Create config file if specified
			if tt.configFile != "" {
				tempDir := t.TempDir()
				configPath := filepath.Join(tempDir, "config.yaml")
				err := os.WriteFile(configPath, []byte(tt.configFile), 0644)
				require.NoError(t, err)

				viper.SetConfigFile(configPath)
				err = viper.ReadInConfig()
				require.NoError(t, err)
			}

			config, err := Load()

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
				assert.Nil(t, config)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, config)
				assert.Equal(t, tt.wantConfig.APIKey, config.APIKey)
				assert.Equal(t, tt.wantConfig.Model, config.Model)
				assert.Equal(t, tt.wantConfig.Timeout, config.Timeout)
				assert.Equal(t, tt.wantConfig.Temperature, config.Temperature)
				
				// Check optional fields if they were set in the test
				if tt.wantConfig.MaxTokens != 0 {
					assert.Equal(t, tt.wantConfig.MaxTokens, config.MaxTokens)
				}
				if tt.wantConfig.OutputFormat != "" {
					assert.Equal(t, tt.wantConfig.OutputFormat, config.OutputFormat)
				}
				if tt.wantConfig.SearchMode != "" {
					assert.Equal(t, tt.wantConfig.SearchMode, config.SearchMode)
				}
				if tt.wantConfig.TopP != 0 {
					assert.Equal(t, tt.wantConfig.TopP, config.TopP)
				}
				if tt.wantConfig.TopK != 0 {
					assert.Equal(t, tt.wantConfig.TopK, config.TopK)
				}
				assert.Equal(t, tt.wantConfig.Debug, config.Debug)
				assert.Equal(t, tt.wantConfig.Stream, config.Stream)
				assert.Equal(t, tt.wantConfig.ReturnImages, config.ReturnImages)
				assert.Equal(t, tt.wantConfig.ReturnRelated, config.ReturnRelated)
			}
		})
	}
}

func TestConfig_LoadWithDotEnv(t *testing.T) {
	// Clean up environment
	for _, envVar := range []string{"PERPLEXITY_API_KEY", "PERPLEXITY_MODEL", "PERPLEXITY_TIMEOUT"} {
		os.Unsetenv(envVar)
	}
	
	// Reset viper state
	viper.Reset()
	
	// Set defaults
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)
	viper.SetDefault("temperature", 0.2)
	viper.SetDefault("max_tokens", 1000)
	viper.SetDefault("output", "text")

	// Create a temporary directory with a .env file
	tempDir := t.TempDir()
	originalDir, err := os.Getwd()
	require.NoError(t, err)
	
	// Change to temp dir to test .env loading
	err = os.Chdir(tempDir)
	require.NoError(t, err)
	defer os.Chdir(originalDir)

	// Create .env file
	envContent := `PERPLEXITY_API_KEY=dotenv-key
PERPLEXITY_MODEL=sonar-reasoning
PERPLEXITY_TIMEOUT=60
`
	err = os.WriteFile(".env", []byte(envContent), 0644)
	require.NoError(t, err)

	// Configure viper for env vars
	viper.SetEnvPrefix("PERPLEXITY")
	viper.AutomaticEnv()
	
	// Bind environment variables
	viper.BindEnv("api_key", "PERPLEXITY_API_KEY")
	viper.BindEnv("model", "PERPLEXITY_MODEL")
	viper.BindEnv("timeout", "PERPLEXITY_TIMEOUT")

	config, err := Load()

	assert.NoError(t, err)
	require.NotNil(t, config)
	assert.Equal(t, "dotenv-key", config.APIKey)
	assert.Equal(t, "sonar-reasoning", config.Model)
	assert.Equal(t, 60, config.Timeout)
}

func TestConfig_ConfigPrecedence(t *testing.T) {
	// Clean up environment
	for _, envVar := range []string{"PERPLEXITY_API_KEY", "PERPLEXITY_MODEL", "PERPLEXITY_TIMEOUT", "PERPLEXITY_TEMPERATURE"} {
		os.Unsetenv(envVar)
	}
	
	// Reset viper state
	viper.Reset()
	
	// Set defaults
	viper.SetDefault("model", "default-model")
	viper.SetDefault("timeout", 10)
	viper.SetDefault("temperature", 0.1)

	tempDir := t.TempDir()
	
	// Create config file
	configPath := filepath.Join(tempDir, "config.yaml")
	configContent := `
api_key: config-key
model: config-model
timeout: 20
temperature: 0.2
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	// Configure viper
	viper.SetEnvPrefix("PERPLEXITY")
	viper.AutomaticEnv()
	
	// Bind environment variables
	viper.BindEnv("api_key", "PERPLEXITY_API_KEY")
	viper.BindEnv("model", "PERPLEXITY_MODEL")
	
	viper.SetConfigFile(configPath)
	err = viper.ReadInConfig()
	require.NoError(t, err)

	// Set environment variable (should override config file)
	os.Setenv("PERPLEXITY_API_KEY", "env-key")
	os.Setenv("PERPLEXITY_MODEL", "env-model")
	defer os.Unsetenv("PERPLEXITY_API_KEY")
	defer os.Unsetenv("PERPLEXITY_MODEL")

	config, err := Load()

	assert.NoError(t, err)
	require.NotNil(t, config)
	
	// Environment variables should take precedence over config file
	assert.Equal(t, "env-key", config.APIKey)
	assert.Equal(t, "env-model", config.Model)
	
	// Config file should take precedence over defaults
	assert.Equal(t, 20, config.Timeout)
	assert.Equal(t, 0.2, config.Temperature)
}

func TestConfig_InvalidYAML(t *testing.T) {
	// Clean up environment
	for _, envVar := range []string{"PERPLEXITY_API_KEY", "PERPLEXITY_MODEL", "PERPLEXITY_TIMEOUT"} {
		os.Unsetenv(envVar)
	}
	
	// Reset viper state
	viper.Reset()
	
	// Set defaults
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)
	viper.SetDefault("temperature", 0.2)

	// Configure viper
	viper.SetEnvPrefix("PERPLEXITY")
	viper.AutomaticEnv()
	
	// Bind environment variables
	viper.BindEnv("api_key", "PERPLEXITY_API_KEY")

	// Set API key to avoid validation error
	os.Setenv("PERPLEXITY_API_KEY", "test-key")
	defer os.Unsetenv("PERPLEXITY_API_KEY")

	tempDir := t.TempDir()
	
	// Create invalid YAML config file
	configPath := filepath.Join(tempDir, "config.yaml")
	invalidYAML := `
api_key: test
model: [invalid: yaml structure
timeout: not-a-number
`
	err := os.WriteFile(configPath, []byte(invalidYAML), 0644)
	require.NoError(t, err)

	viper.SetConfigFile(configPath)
	
	// This should not cause a fatal error, viper will just skip the invalid config
	viper.ReadInConfig()

	config, err := Load()
	
	// Should still work with environment variable
	assert.NoError(t, err)
	require.NotNil(t, config)
	assert.Equal(t, "test-key", config.APIKey)
}

func TestConfig_EmptyAPIKey(t *testing.T) {
	// Clean up environment
	for _, envVar := range []string{"PERPLEXITY_API_KEY", "PERPLEXITY_MODEL", "PERPLEXITY_TIMEOUT"} {
		os.Unsetenv(envVar)
	}
	
	// Reset viper state
	viper.Reset()
	
	// Set defaults but no API key
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)
	viper.SetDefault("temperature", 0.2)

	viper.SetEnvPrefix("PERPLEXITY")
	viper.AutomaticEnv()

	config, err := Load()

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "API key is required")
	assert.Nil(t, config)
}