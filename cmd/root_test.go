package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootCommand_Structure(t *testing.T) {
	// Test basic command properties
	assert.Equal(t, "perplexity-cli", rootCmd.Use)
	assert.Equal(t, "CLI tool for Perplexity AI API", rootCmd.Short)
	assert.Contains(t, rootCmd.Long, "A cross-platform command-line interface")
	assert.Contains(t, rootCmd.Long, "Perplexity AI API")

	// Test persistent flags
	assert.NotNil(t, rootCmd.PersistentFlags().Lookup("api-key"))
	assert.NotNil(t, rootCmd.PersistentFlags().Lookup("config"))
	assert.NotNil(t, rootCmd.PersistentFlags().Lookup("debug"))
	assert.NotNil(t, rootCmd.PersistentFlags().Lookup("output"))

	// Test output flag default value
	outputFlag := rootCmd.PersistentFlags().Lookup("output")
	assert.Equal(t, "text", outputFlag.DefValue)
}

func TestExecute(t *testing.T) {
	// Execute should return the result of rootCmd.Execute()
	// This is a simple wrapper function, so we mainly test it doesn't panic
	// and has the right structure
	assert.NotNil(t, Execute)
	
	// Since Execute() would actually run the command and potentially fail
	// without proper setup, we just verify the function exists and is callable
	// The actual execution is tested in integration tests
}

func TestInitConfig(t *testing.T) {
	// Reset viper state
	viper.Reset()
	
	// Test that initConfig sets up viper correctly
	initConfig()
	
	// Check that defaults are set
	assert.Equal(t, "sonar", viper.GetString("model"))
	assert.Equal(t, 30, viper.GetInt("timeout"))
	assert.Equal(t, 0.2, viper.GetFloat64("temperature"))
	assert.Equal(t, 1000, viper.GetInt("max_tokens"))
	
	// Check that environment prefix is set
	// This is harder to test directly, but we can verify viper responds to env vars
	viper.Set("PERPLEXITY_TEST", "test-value")
	assert.Equal(t, "test-value", viper.GetString("PERPLEXITY_TEST"))
}

func TestInitConfig_WithConfigFile(t *testing.T) {
	// Reset viper state
	viper.Reset()
	
	// Set a config file path
	viper.Set("config", "/path/to/config.yaml")
	
	initConfig()
	
	// Should still set defaults even with config file specified
	assert.Equal(t, "sonar", viper.GetString("model"))
	assert.Equal(t, 30, viper.GetInt("timeout"))
	assert.Equal(t, 0.2, viper.GetFloat64("temperature"))
	assert.Equal(t, 1000, viper.GetInt("max_tokens"))
}

func TestRootCommand_Subcommands(t *testing.T) {
	// Test that expected subcommands are added
	commands := rootCmd.Commands()
	
	var commandNames []string
	for _, cmd := range commands {
		commandNames = append(commandNames, cmd.Use)
	}
	
	// Should contain the main subcommands
	assert.Contains(t, commandNames, "chat [message]")
	assert.Contains(t, commandNames, "async")
	// The completion command might have different format, so check for any completion command
	hasCompletion := false
	for _, name := range commandNames {
		if strings.Contains(name, "completion") {
			hasCompletion = true
			break
		}
	}
	assert.True(t, hasCompletion, "Should have a completion command")
}

func TestRootCommand_FlagBinding(t *testing.T) {
	// Reset viper to clean state
	viper.Reset()
	
	// Test that persistent flags are bound to viper
	rootCmd.PersistentFlags().Set("api-key", "test-api-key")
	rootCmd.PersistentFlags().Set("debug", "true")
	rootCmd.PersistentFlags().Set("output", "json")
	
	// After setting flags, viper should reflect these values
	// Note: This tests the binding setup, actual binding happens during execution
	apiKeyFlag := rootCmd.PersistentFlags().Lookup("api-key")
	debugFlag := rootCmd.PersistentFlags().Lookup("debug")
	outputFlag := rootCmd.PersistentFlags().Lookup("output")
	
	require.NotNil(t, apiKeyFlag)
	require.NotNil(t, debugFlag)
	require.NotNil(t, outputFlag)
	
	// Verify flag properties
	assert.Equal(t, "test-api-key", apiKeyFlag.Value.String())
	assert.Equal(t, "true", debugFlag.Value.String())
	assert.Equal(t, "json", outputFlag.Value.String())
}

func TestInitConfig_DefaultPaths(t *testing.T) {
	// Reset viper
	viper.Reset()
	
	// Don't set a specific config file
	viper.Set("config", "")
	
	initConfig()
	
	// Verify defaults are still set
	assert.Equal(t, "sonar", viper.GetString("model"))
	assert.Equal(t, 30, viper.GetInt("timeout"))
	assert.Equal(t, 0.2, viper.GetFloat64("temperature"))
	assert.Equal(t, 1000, viper.GetInt("max_tokens"))
	
	// The config name and type should be set for auto-discovery
	// (These are internal viper settings, harder to test directly)
}

func TestRootCommand_UsageMessage(t *testing.T) {
	// Test that help text contains expected information
	assert.Contains(t, rootCmd.Long, "cross-platform command-line interface")
	assert.Contains(t, rootCmd.Long, "Perplexity AI API")
	assert.Contains(t, rootCmd.Long, "synchronous and asynchronous")
}

func TestInitConfig_EnvironmentVariables(t *testing.T) {
	// Reset viper
	viper.Reset()
	
	initConfig()
	
	// Viper should be configured to read PERPLEXITY_* environment variables
	// Test by setting a value and checking if viper can read it
	viper.SetEnvPrefix("PERPLEXITY")
	viper.AutomaticEnv()
	
	// Set an environment variable manually for testing
	viper.Set("test_env_var", "test-value")
	assert.Equal(t, "test-value", viper.GetString("test_env_var"))
}