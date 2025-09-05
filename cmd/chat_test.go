package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/perplexity-cli/perplexity-cli/internal/api"
	"github.com/perplexity-cli/perplexity-cli/internal/config"
)

// MockAPIClient for testing
type MockAPIClient struct {
	mock.Mock
}

func (m *MockAPIClient) ChatCompletion(ctx context.Context, req api.ChatRequest) (*api.ChatResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*api.ChatResponse), args.Error(1)
}

func TestBuildMessages(t *testing.T) {
	tests := []struct {
		name           string
		message        string
		systemMessage  string
		expectedLength int
		expectedRoles  []string
	}{
		{
			name:           "user message only",
			message:        "Hello world",
			systemMessage:  "",
			expectedLength: 1,
			expectedRoles:  []string{"user"},
		},
		{
			name:           "system and user messages",
			message:        "Hello world",
			systemMessage:  "You are a helpful assistant",
			expectedLength: 2,
			expectedRoles:  []string{"system", "user"},
		},
		{
			name:           "empty system message ignored",
			message:        "Hello world",
			systemMessage:  "",
			expectedLength: 1,
			expectedRoles:  []string{"user"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{}
			cmd.Flags().String("system", "", "system message")
			if tt.systemMessage != "" {
				cmd.Flags().Set("system", tt.systemMessage)
			}

			messages := buildMessages(cmd, tt.message)

			assert.Len(t, messages, tt.expectedLength)
			for i, expectedRole := range tt.expectedRoles {
				assert.Equal(t, expectedRole, messages[i].Role)
			}

			// User message should always be last and contain the input
			userMsg := messages[len(messages)-1]
			assert.Equal(t, "user", userMsg.Role)
			assert.Equal(t, tt.message, userMsg.Content)

			// If system message exists, it should be first
			if tt.systemMessage != "" {
				assert.Equal(t, "system", messages[0].Role)
				assert.Equal(t, tt.systemMessage, messages[0].Content)
			}
		})
	}
}

func TestGetStringWithFallback(t *testing.T) {
	tests := []struct {
		name     string
		flagSet  bool
		flagVal  string
		fallback string
		expected string
	}{
		{
			name:     "flag not set, use fallback",
			flagSet:  false,
			fallback: "default-value",
			expected: "default-value",
		},
		{
			name:     "flag set with value",
			flagSet:  true,
			flagVal:  "flag-value",
			fallback: "default-value",
			expected: "flag-value",
		},
		{
			name:     "flag set but empty, use fallback",
			flagSet:  true,
			flagVal:  "",
			fallback: "default-value",
			expected: "default-value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{}
			cmd.Flags().String("test-flag", "", "test flag")

			if tt.flagSet {
				cmd.Flags().Set("test-flag", tt.flagVal)
			}

			result := getStringWithFallback(cmd, "test-flag", tt.fallback)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHandleAPIError(t *testing.T) {
	tests := []struct {
		name        string
		inputError  error
		expectedMsg string
	}{
		{
			name:        "non-API error",
			inputError:  assert.AnError,
			expectedMsg: assert.AnError.Error(),
		},
		{
			name: "401 unauthorized",
			inputError: &api.APIError{
				StatusCode: 401,
				Message:    "Invalid API key",
			},
			expectedMsg: "authentication failed: check your API key",
		},
		{
			name: "429 rate limit",
			inputError: &api.APIError{
				StatusCode: 429,
				Message:    "Too many requests",
			},
			expectedMsg: "rate limit exceeded: please wait before making more requests",
		},
		{
			name: "400 bad request",
			inputError: &api.APIError{
				StatusCode: 400,
				Message:    "Invalid model",
			},
			expectedMsg: "invalid request: Invalid model",
		},
		{
			name: "500 server error",
			inputError: &api.APIError{
				StatusCode: 500,
				Message:    "Internal server error",
			},
			expectedMsg: "API error: Internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handleAPIError(tt.inputError)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedMsg)
		})
	}
}

func TestFormatOutput_JSON(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	cfg := &config.Config{OutputFormat: "json"}
	cmd := &cobra.Command{}
	resp := &api.ChatResponse{
		ID:    "test-id",
		Model: "sonar",
		Choices: []api.Choice{
			{
				Message: api.ChatMessage{
					Role:    "assistant",
					Content: "Test response",
				},
			},
		},
	}

	err := formatOutput(cfg, cmd, resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	
	// Verify JSON output
	var result api.ChatResponse
	err = json.Unmarshal(buf.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, resp.ID, result.ID)
	assert.Equal(t, resp.Model, result.Model)
}

func TestFormatOutput_Text(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	cfg := &config.Config{OutputFormat: "text"}
	cmd := &cobra.Command{}
	cmd.Flags().Bool("citations", false, "citations flag")
	
	resp := &api.ChatResponse{
		Choices: []api.Choice{
			{
				Message: api.ChatMessage{
					Role:    "assistant",
					Content: "Test response content",
				},
			},
		},
	}

	err := formatOutput(cfg, cmd, resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	assert.Equal(t, "Test response content", buf.String())
}

func TestFormatOutput_TextWithCitations(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	cfg := &config.Config{OutputFormat: "text"}
	cmd := &cobra.Command{}
	cmd.Flags().Bool("citations", false, "citations flag")
	cmd.Flags().Set("citations", "true")
	
	resp := &api.ChatResponse{
		Choices: []api.Choice{
			{
				Message: api.ChatMessage{
					Role:    "assistant",
					Content: "Test response",
				},
			},
		},
		SearchResults: []api.SearchResult{
			{
				Title: "Example Article",
				URL:   "https://example.com/article",
			},
		},
	}

	err := formatOutput(cfg, cmd, resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Test response")
	assert.Contains(t, output, "Sources:")
	assert.Contains(t, output, "1. Example Article - https://example.com/article")
}

func TestFormatOutput_InvalidFormat(t *testing.T) {
	cfg := &config.Config{OutputFormat: "invalid"}
	cmd := &cobra.Command{}
	resp := &api.ChatResponse{}

	err := formatOutput(cfg, cmd, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown output format: invalid")
}

func TestOutputText_NoChoices(t *testing.T) {
	cmd := &cobra.Command{}
	resp := &api.ChatResponse{Choices: []api.Choice{}}

	err := outputText(cmd, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no response received")
}

func TestRunChatCommand_EmptyMessage(t *testing.T) {
	// Setup
	viper.Reset()
	viper.Set("api_key", "test-key")
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)
	viper.SetDefault("temperature", 0.2)

	cmd := &cobra.Command{}
	cmd.Flags().String("model", "", "model flag")
	cmd.Flags().String("system", "", "system flag")
	cmd.Flags().Float64("temperature", -1, "temperature flag")
	cmd.Flags().Int("max-tokens", -1, "max-tokens flag")
	cmd.Flags().String("search-mode", "", "search-mode flag")
	cmd.Flags().Bool("citations", false, "citations flag")
	cmd.Flags().Bool("images", false, "images flag")
	cmd.Flags().Bool("related", false, "related flag")

	err := runChatCommand(cmd, []string{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "message cannot be empty")
}

func TestRunChatCommand_ConfigLoadError(t *testing.T) {
	// Setup with missing API key to force config error
	viper.Reset()
	
	cmd := &cobra.Command{}
	err := runChatCommand(cmd, []string{"test message"})
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "loading config")
}

func TestChatCommand_FlagIntegration(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expectedMsg string
	}{
		{
			name:        "minimum args requirement",
			args:        []string{},
			expectedMsg: "", // Should not error on args, but on empty message
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test that the command accepts the expected number of args
			err := chatCmd.Args(chatCmd, tt.args)
			if tt.expectedMsg != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestChatCommand_StdinInput(t *testing.T) {
	// Setup
	viper.Reset()
	viper.Set("api_key", "test-key")
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)
	viper.SetDefault("temperature", 0.2)
	viper.SetDefault("output", "text")

	// Mock stdin
	oldStdin := os.Stdin
	r, w, _ := os.Pipe()
	os.Stdin = r

	// Write test input
	go func() {
		defer w.Close()
		w.Write([]byte("test message from stdin"))
	}()

	cmd := &cobra.Command{}
	cmd.Flags().String("model", "", "model flag")
	cmd.Flags().String("system", "", "system flag")
	cmd.Flags().Float64("temperature", -1, "temperature flag")
	cmd.Flags().Int("max-tokens", -1, "max-tokens flag")
	cmd.Flags().String("search-mode", "", "search-mode flag")
	cmd.Flags().Bool("citations", false, "citations flag")
	cmd.Flags().Bool("images", false, "images flag")
	cmd.Flags().Bool("related", false, "related flag")

	err := runChatCommand(cmd, []string{}) // No args, should read from stdin
	
	// Restore stdin
	os.Stdin = oldStdin
	
	// Should fail at API call stage, not at input reading stage
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "message cannot be empty")
	assert.NotContains(t, err.Error(), "reading from stdin")
}

func TestChatCommand_Parameters(t *testing.T) {
	// Test that all expected flags are registered
	assert.NotNil(t, chatCmd.Flags().Lookup("model"))
	assert.NotNil(t, chatCmd.Flags().Lookup("system"))
	assert.NotNil(t, chatCmd.Flags().Lookup("temperature"))
	assert.NotNil(t, chatCmd.Flags().Lookup("max-tokens"))
	assert.NotNil(t, chatCmd.Flags().Lookup("search-mode"))
	assert.NotNil(t, chatCmd.Flags().Lookup("citations"))
	assert.NotNil(t, chatCmd.Flags().Lookup("images"))
	assert.NotNil(t, chatCmd.Flags().Lookup("related"))

	// Test command properties
	assert.Equal(t, "chat [message]", chatCmd.Use)
	assert.Equal(t, "Send a message to Perplexity AI", chatCmd.Short)
	assert.Contains(t, chatCmd.Long, "Send a message to Perplexity AI")
}

func TestJoinArgsMessage(t *testing.T) {
	// Test message joining from args
	cmd := &cobra.Command{}
	cmd.Flags().String("model", "", "model flag")
	cmd.Flags().String("system", "", "system flag")
	cmd.Flags().Float64("temperature", -1, "temperature flag")
	cmd.Flags().Int("max-tokens", -1, "max-tokens flag")
	cmd.Flags().String("search-mode", "", "search-mode flag")
	cmd.Flags().Bool("citations", false, "citations flag")
	cmd.Flags().Bool("images", false, "images flag")
	cmd.Flags().Bool("related", false, "related flag")

	// Setup minimal config
	viper.Reset()
	viper.Set("api_key", "test-key")
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)

	args := []string{"hello", "world", "from", "perplexity"}
	
	err := runChatCommand(cmd, args)
	
	// Should fail at API call (not config), meaning message was processed correctly
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "message cannot be empty")
	assert.NotContains(t, err.Error(), "loading config")
}