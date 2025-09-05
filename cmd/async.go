package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	
	"github.com/spf13/cobra"
	"github.com/perplexity-cli/perplexity-cli/internal/api"
	"github.com/perplexity-cli/perplexity-cli/internal/config"
)

var asyncCmd = &cobra.Command{
	Use:   "async",
	Short: "Asynchronous chat completion operations",
	Long:  `Commands for creating and managing asynchronous chat completions.`,
}

var asyncCreateCmd = &cobra.Command{
	Use:   "create [message]",
	Short: "Create an asynchronous chat completion",
	Long: `Create an asynchronous chat completion request.
	
The message can be provided as arguments or piped from stdin.
Returns the request ID which can be used to check status and retrieve results.`,
	Args:  cobra.MinimumNArgs(0),
	RunE:  runAsyncCreateCommand,
}

var asyncListCmd = &cobra.Command{
	Use:   "list",
	Short: "List asynchronous chat completions",
	Long:  `List your asynchronous chat completion requests with their current status.`,
	RunE:  runAsyncListCommand,
}

var asyncGetCmd = &cobra.Command{
	Use:   "get [request-id]",
	Short: "Get asynchronous chat completion result",
	Long: `Get the result of a specific asynchronous chat completion request.
	
Provide the request ID returned when you created the async request.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runAsyncGetCommand,
}

func init() {
	rootCmd.AddCommand(asyncCmd)
	asyncCmd.AddCommand(asyncCreateCmd)
	asyncCmd.AddCommand(asyncListCmd)
	asyncCmd.AddCommand(asyncGetCmd)
	
	// Add flags similar to chat command for create
	asyncCreateCmd.Flags().String("model", "", "model to use for completion")
	asyncCreateCmd.Flags().String("system", "", "system message to set context")
	asyncCreateCmd.Flags().Float64("temperature", -1, "temperature for response randomness (0-2)")
	asyncCreateCmd.Flags().Int("max-tokens", -1, "maximum tokens in response")
	asyncCreateCmd.Flags().String("search-mode", "", "search mode (web|academic)")
	asyncCreateCmd.Flags().Bool("images", false, "return images in search results")
	asyncCreateCmd.Flags().Bool("related", false, "return related questions")
	
	// Add flags for list command
	asyncListCmd.Flags().Int("limit", 20, "maximum number of results")
	asyncListCmd.Flags().String("next-token", "", "pagination token for next page")
}

func runAsyncCreateCommand(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	
	// Get message from args or stdin
	var message string
	if len(args) > 0 {
		message = strings.Join(args, " ")
	} else {
		// Read from stdin
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("reading from stdin: %w", err)
		}
		message = strings.TrimSpace(string(input))
	}
	
	if message == "" {
		return fmt.Errorf("message cannot be empty")
	}
	
	// Build request similar to chat command
	req := api.ChatRequest{
		Model:    getStringWithFallback(cmd, "model", cfg.Model),
		Messages: buildMessages(cmd, message),
	}
	
	// Set optional parameters
	if temp := cmd.Flags().Lookup("temperature"); temp.Changed {
		if val, err := cmd.Flags().GetFloat64("temperature"); err == nil && val >= 0 {
			req.Temperature = val
		}
	} else if cfg.Temperature > 0 {
		req.Temperature = cfg.Temperature
	}
	
	if maxTokens := cmd.Flags().Lookup("max-tokens"); maxTokens.Changed {
		if val, err := cmd.Flags().GetInt("max-tokens"); err == nil && val > 0 {
			req.MaxTokens = val
		}
	} else if cfg.MaxTokens > 0 {
		req.MaxTokens = cfg.MaxTokens
	}
	
	if searchMode, _ := cmd.Flags().GetString("search-mode"); searchMode != "" {
		req.SearchMode = searchMode
	} else if cfg.SearchMode != "" {
		req.SearchMode = cfg.SearchMode
	}
	
	if images, _ := cmd.Flags().GetBool("images"); images {
		req.ReturnImages = true
	} else if cfg.ReturnImages {
		req.ReturnImages = true
	}
	
	if related, _ := cmd.Flags().GetBool("related"); related {
		req.ReturnRelatedQuestions = true
	} else if cfg.ReturnRelated {
		req.ReturnRelatedQuestions = true
	}
	
	// Create client and make async request
	client := api.NewClient(cfg.APIKey, time.Duration(cfg.Timeout)*time.Second)
	ctx := context.Background()
	
	resp, err := client.CreateAsyncChatCompletion(ctx, req)
	if err != nil {
		return handleAPIError(err)
	}
	
	// Format and display output
	return formatAsyncResponse(cfg, resp)
}

func runAsyncListCommand(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	
	// Get pagination parameters
	limit, _ := cmd.Flags().GetInt("limit")
	nextToken, _ := cmd.Flags().GetString("next-token")
	
	// Create client and make request
	client := api.NewClient(cfg.APIKey, time.Duration(cfg.Timeout)*time.Second)
	ctx := context.Background()
	
	resp, err := client.ListAsyncChatCompletions(ctx, limit, nextToken)
	if err != nil {
		return handleAPIError(err)
	}
	
	// Format and display output
	return formatAsyncListResponse(cfg, resp)
}

func runAsyncGetCommand(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	
	requestID := args[0]
	
	// Create client and make request
	client := api.NewClient(cfg.APIKey, time.Duration(cfg.Timeout)*time.Second)
	ctx := context.Background()
	
	resp, err := client.GetAsyncChatCompletion(ctx, requestID)
	if err != nil {
		return handleAPIError(err)
	}
	
	// Format and display output
	return formatAsyncResponse(cfg, resp)
}

func formatAsyncResponse(cfg *config.Config, resp *api.AsyncResponse) error {
	switch cfg.OutputFormat {
	case "json":
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(resp)
	case "text":
		return formatAsyncTextResponse(resp)
	default:
		return fmt.Errorf("unknown output format: %s", cfg.OutputFormat)
	}
}

func formatAsyncTextResponse(resp *api.AsyncResponse) error {
	fmt.Printf("Request ID: %s\n", resp.ID)
	fmt.Printf("Model: %s\n", resp.Model)
	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("Created: %s\n", formatTimestamp(resp.CreatedAt))
	
	if resp.StartedAt != nil {
		fmt.Printf("Started: %s\n", formatTimestamp(*resp.StartedAt))
	}
	
	if resp.CompletedAt != nil {
		fmt.Printf("Completed: %s\n", formatTimestamp(*resp.CompletedAt))
	}
	
	if resp.FailedAt != nil {
		fmt.Printf("Failed: %s\n", formatTimestamp(*resp.FailedAt))
	}
	
	if resp.ErrorMsg != "" {
		fmt.Printf("Error: %s\n", resp.ErrorMsg)
	}
	
	// If completed, show the response content
	if resp.Status == api.StatusCompleted && resp.Response != nil {
		fmt.Println("\nResponse:")
		if len(resp.Response.Choices) > 0 {
			fmt.Printf("%s\n", resp.Response.Choices[0].Message.Content)
		}
	}
	
	return nil
}

func formatAsyncListResponse(cfg *config.Config, resp *api.AsyncListResponse) error {
	switch cfg.OutputFormat {
	case "json":
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(resp)
	case "text":
		return formatAsyncListTextResponse(resp)
	default:
		return fmt.Errorf("unknown output format: %s", cfg.OutputFormat)
	}
}

func formatAsyncListTextResponse(resp *api.AsyncListResponse) error {
	if len(resp.Requests) == 0 {
		fmt.Println("No async requests found.")
		return nil
	}
	
	fmt.Printf("Found %d async requests:\n\n", len(resp.Requests))
	
	for _, req := range resp.Requests {
		fmt.Printf("ID: %s\n", req.ID)
		fmt.Printf("Model: %s\n", req.Model)
		fmt.Printf("Status: %s\n", req.Status)
		fmt.Printf("Created: %s\n", formatTimestamp(req.CreatedAt))
		
		if req.CompletedAt != nil {
			fmt.Printf("Completed: %s\n", formatTimestamp(*req.CompletedAt))
		}
		
		if req.FailedAt != nil {
			fmt.Printf("Failed: %s\n", formatTimestamp(*req.FailedAt))
		}
		
		fmt.Println()
	}
	
	if resp.NextToken != "" {
		fmt.Printf("Next page available. Use --next-token=%s\n", resp.NextToken)
	}
	
	return nil
}

func formatTimestamp(timestamp int64) string {
	return time.Unix(timestamp, 0).Format("2006-01-02 15:04:05 UTC")
}