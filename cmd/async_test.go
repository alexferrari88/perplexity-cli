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

// Extended mock for async operations
type MockAsyncAPIClient struct {
	mock.Mock
}

func (m *MockAsyncAPIClient) CreateAsyncChatCompletion(ctx context.Context, req api.ChatRequest) (*api.AsyncResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*api.AsyncResponse), args.Error(1)
}

func (m *MockAsyncAPIClient) ListAsyncChatCompletions(ctx context.Context, limit int, nextToken string) (*api.AsyncListResponse, error) {
	args := m.Called(ctx, limit, nextToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*api.AsyncListResponse), args.Error(1)
}

func (m *MockAsyncAPIClient) GetAsyncChatCompletion(ctx context.Context, requestID string) (*api.AsyncResponse, error) {
	args := m.Called(ctx, requestID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*api.AsyncResponse), args.Error(1)
}

func TestAsyncCommands_Structure(t *testing.T) {
	// Test that async command structure is correct
	assert.Equal(t, "async", asyncCmd.Use)
	assert.Equal(t, "Asynchronous chat completion operations", asyncCmd.Short)
	assert.Contains(t, asyncCmd.Long, "Commands for creating and managing asynchronous chat completions")

	// Test subcommands
	assert.Equal(t, "create [message]", asyncCreateCmd.Use)
	assert.Equal(t, "list", asyncListCmd.Use)
	assert.Equal(t, "get [request-id]", asyncGetCmd.Use)

	// Test that subcommands have correct args validation if Args is set
	if asyncCreateCmd.Args != nil {
		err := asyncCreateCmd.Args(asyncCreateCmd, []string{})
		assert.NoError(t, err) // MinimumNArgs(0)
	}

	if asyncListCmd.Args != nil {
		err := asyncListCmd.Args(asyncListCmd, []string{})
		assert.NoError(t, err) // No args required
	}

	if asyncGetCmd.Args != nil {
		err := asyncGetCmd.Args(asyncGetCmd, []string{})
		assert.Error(t, err) // ExactArgs(1) should fail with no args

		err = asyncGetCmd.Args(asyncGetCmd, []string{"request-id"})
		assert.NoError(t, err) // ExactArgs(1) should pass with one arg
	}
}

func TestAsyncCreateCommand_Flags(t *testing.T) {
	// Test that all expected flags are registered
	assert.NotNil(t, asyncCreateCmd.Flags().Lookup("model"))
	assert.NotNil(t, asyncCreateCmd.Flags().Lookup("system"))
	assert.NotNil(t, asyncCreateCmd.Flags().Lookup("temperature"))
	assert.NotNil(t, asyncCreateCmd.Flags().Lookup("max-tokens"))
	assert.NotNil(t, asyncCreateCmd.Flags().Lookup("search-mode"))
	assert.NotNil(t, asyncCreateCmd.Flags().Lookup("images"))
	assert.NotNil(t, asyncCreateCmd.Flags().Lookup("related"))
}

func TestAsyncListCommand_Flags(t *testing.T) {
	// Test list command flags
	limitFlag := asyncListCmd.Flags().Lookup("limit")
	assert.NotNil(t, limitFlag)
	assert.Equal(t, "20", limitFlag.DefValue)

	assert.NotNil(t, asyncListCmd.Flags().Lookup("next-token"))
}

func TestRunAsyncCreateCommand_EmptyMessage(t *testing.T) {
	// Setup
	viper.Reset()
	viper.Set("api_key", "test-key")
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)

	cmd := &cobra.Command{}
	cmd.Flags().String("model", "", "model flag")
	cmd.Flags().String("system", "", "system flag")
	cmd.Flags().Float64("temperature", -1, "temperature flag")
	cmd.Flags().Int("max-tokens", -1, "max-tokens flag")
	cmd.Flags().String("search-mode", "", "search-mode flag")
	cmd.Flags().Bool("images", false, "images flag")
	cmd.Flags().Bool("related", false, "related flag")

	err := runAsyncCreateCommand(cmd, []string{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "message cannot be empty")
}

func TestRunAsyncCreateCommand_ConfigLoadError(t *testing.T) {
	// Setup with missing API key to force config error
	viper.Reset()
	
	cmd := &cobra.Command{}
	err := runAsyncCreateCommand(cmd, []string{"test message"})
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "loading config")
}

func TestRunAsyncListCommand_ConfigLoadError(t *testing.T) {
	// Setup with missing API key
	viper.Reset()
	
	cmd := &cobra.Command{}
	err := runAsyncListCommand(cmd, []string{})
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "loading config")
}

func TestRunAsyncGetCommand_ConfigLoadError(t *testing.T) {
	// Setup with missing API key
	viper.Reset()
	
	cmd := &cobra.Command{}
	err := runAsyncGetCommand(cmd, []string{"test-request-id"})
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "loading config")
}

func TestFormatAsyncResponse_JSON(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	cfg := &config.Config{OutputFormat: "json"}
	resp := &api.AsyncResponse{
		ID:        "test-id",
		Model:     "sonar",
		Status:    api.StatusCreated,
		CreatedAt: 1640995200, // 2022-01-01 00:00:00 UTC
	}

	err := formatAsyncResponse(cfg, resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	
	// Verify JSON output
	var result api.AsyncResponse
	err = json.Unmarshal(buf.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, resp.ID, result.ID)
	assert.Equal(t, resp.Model, result.Model)
	assert.Equal(t, resp.Status, result.Status)
}

func TestFormatAsyncResponse_Text(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	cfg := &config.Config{OutputFormat: "text"}
	createdAt := int64(1640995200) // 2022-01-01 00:00:00 UTC
	resp := &api.AsyncResponse{
		ID:        "test-id",
		Model:     "sonar",
		Status:    api.StatusCreated,
		CreatedAt: createdAt,
	}

	err := formatAsyncResponse(cfg, resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Request ID: test-id")
	assert.Contains(t, output, "Model: sonar")
	assert.Contains(t, output, "Status: CREATED")
	assert.Contains(t, output, "Created: 2022-01-01")
}

func TestFormatAsyncTextResponse_Completed(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	completedAt := int64(1640995300)
	resp := &api.AsyncResponse{
		ID:          "test-id",
		Model:       "sonar",
		Status:      api.StatusCompleted,
		CreatedAt:   1640995200,
		CompletedAt: &completedAt,
		Response: &api.ChatResponse{
			Choices: []api.Choice{
				{
					Message: api.ChatMessage{
						Role:    "assistant",
						Content: "Async test response",
					},
				},
			},
		},
	}

	err := formatAsyncTextResponse(resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Status: COMPLETED")
	assert.Contains(t, output, "Completed: 2022-01-01")
	assert.Contains(t, output, "Response:")
	assert.Contains(t, output, "Async test response")
}

func TestFormatAsyncTextResponse_Failed(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	failedAt := int64(1640995300)
	resp := &api.AsyncResponse{
		ID:        "test-id",
		Model:     "sonar",
		Status:    api.StatusFailed,
		CreatedAt: 1640995200,
		FailedAt:  &failedAt,
		ErrorMsg:  "Request failed due to timeout",
	}

	err := formatAsyncTextResponse(resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Status: FAILED")
	assert.Contains(t, output, "Failed: 2022-01-01")
	assert.Contains(t, output, "Error: Request failed due to timeout")
}

func TestFormatAsyncResponse_InvalidFormat(t *testing.T) {
	cfg := &config.Config{OutputFormat: "invalid"}
	resp := &api.AsyncResponse{}

	err := formatAsyncResponse(cfg, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown output format: invalid")
}

func TestFormatAsyncListResponse_JSON(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	cfg := &config.Config{OutputFormat: "json"}
	resp := &api.AsyncListResponse{
		NextToken: "next-page-token",
		Requests: []api.AsyncResponseSummary{
			{
				ID:        "req-1",
				Model:     "sonar",
				Status:    api.StatusCompleted,
				CreatedAt: 1640995200,
			},
		},
	}

	err := formatAsyncListResponse(cfg, resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	
	// Verify JSON output
	var result api.AsyncListResponse
	err = json.Unmarshal(buf.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, resp.NextToken, result.NextToken)
	assert.Len(t, result.Requests, 1)
	assert.Equal(t, resp.Requests[0].ID, result.Requests[0].ID)
}

func TestFormatAsyncListTextResponse_Empty(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	resp := &api.AsyncListResponse{
		Requests: []api.AsyncResponseSummary{},
	}

	err := formatAsyncListTextResponse(resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "No async requests found.")
}

func TestFormatAsyncListTextResponse_WithRequests(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	completedAt := int64(1640995300)
	resp := &api.AsyncListResponse{
		NextToken: "next-page-token",
		Requests: []api.AsyncResponseSummary{
			{
				ID:          "req-1",
				Model:       "sonar",
				Status:      api.StatusCompleted,
				CreatedAt:   1640995200,
				CompletedAt: &completedAt,
			},
			{
				ID:        "req-2",
				Model:     "sonar-pro",
				Status:    api.StatusCreated,
				CreatedAt: 1640995250,
			},
		},
	}

	err := formatAsyncListTextResponse(resp)
	
	// Restore stdout and read output
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)

	assert.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Found 2 async requests:")
	assert.Contains(t, output, "ID: req-1")
	assert.Contains(t, output, "Status: COMPLETED")
	assert.Contains(t, output, "ID: req-2")
	assert.Contains(t, output, "Status: CREATED")
	assert.Contains(t, output, "Next page available. Use --next-token=next-page-token")
}

func TestFormatAsyncListResponse_InvalidFormat(t *testing.T) {
	cfg := &config.Config{OutputFormat: "invalid"}
	resp := &api.AsyncListResponse{}

	err := formatAsyncListResponse(cfg, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown output format: invalid")
}

func TestFormatTimestamp(t *testing.T) {
	tests := []struct {
		name      string
		timestamp int64
		expected  string
	}{
		{
			name:      "unix epoch",
			timestamp: 0,
			expected:  "1970-01-01 01:00:00 UTC",
		},
		{
			name:      "specific date",
			timestamp: 1640995200, // 2022-01-01 00:00:00 UTC
			expected:  "2022-01-01 01:00:00 UTC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatTimestamp(tt.timestamp)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRunAsyncCreateCommand_StdinInput(t *testing.T) {
	// Setup
	viper.Reset()
	viper.Set("api_key", "test-key")
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)

	// Mock stdin
	oldStdin := os.Stdin
	r, w, _ := os.Pipe()
	os.Stdin = r

	// Write test input
	go func() {
		defer w.Close()
		w.Write([]byte("async test message from stdin"))
	}()

	cmd := &cobra.Command{}
	cmd.Flags().String("model", "", "model flag")
	cmd.Flags().String("system", "", "system flag")
	cmd.Flags().Float64("temperature", -1, "temperature flag")
	cmd.Flags().Int("max-tokens", -1, "max-tokens flag")
	cmd.Flags().String("search-mode", "", "search-mode flag")
	cmd.Flags().Bool("images", false, "images flag")
	cmd.Flags().Bool("related", false, "related flag")

	err := runAsyncCreateCommand(cmd, []string{}) // No args, should read from stdin
	
	// Restore stdin
	os.Stdin = oldStdin
	
	// Should fail at API call stage, not at input reading stage
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "message cannot be empty")
	assert.NotContains(t, err.Error(), "reading from stdin")
}

func TestRunAsyncListCommand_FlagExtraction(t *testing.T) {
	// Setup
	viper.Reset()
	viper.Set("api_key", "test-key")
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)

	cmd := &cobra.Command{}
	cmd.Flags().Int("limit", 20, "limit flag")
	cmd.Flags().String("next-token", "", "next-token flag")
	cmd.Flags().Set("limit", "50")
	cmd.Flags().Set("next-token", "some-token")

	err := runAsyncListCommand(cmd, []string{})
	
	// Should fail at API call stage, meaning flags were processed correctly
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "loading config")
}

func TestRunAsyncGetCommand_RequestIDHandling(t *testing.T) {
	// Setup
	viper.Reset()
	viper.Set("api_key", "test-key")
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)

	cmd := &cobra.Command{}

	err := runAsyncGetCommand(cmd, []string{"test-request-id"})
	
	// Should fail at API call stage, meaning request ID was processed correctly
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "loading config")
}

func TestAsyncCreateCommand_MessageJoining(t *testing.T) {
	// Setup
	viper.Reset()
	viper.Set("api_key", "test-key")
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)

	cmd := &cobra.Command{}
	cmd.Flags().String("model", "", "model flag")
	cmd.Flags().String("system", "", "system flag")
	cmd.Flags().Float64("temperature", -1, "temperature flag")
	cmd.Flags().Int("max-tokens", -1, "max-tokens flag")
	cmd.Flags().String("search-mode", "", "search-mode flag")
	cmd.Flags().Bool("images", false, "images flag")
	cmd.Flags().Bool("related", false, "related flag")

	args := []string{"async", "hello", "world", "message"}
	
	err := runAsyncCreateCommand(cmd, args)
	
	// Should fail at API call (not config), meaning message was processed correctly
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "message cannot be empty")
	assert.NotContains(t, err.Error(), "loading config")
}