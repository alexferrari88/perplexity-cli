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
	"github.com/spf13/viper"
	"github.com/perplexity-cli/perplexity-cli/internal/api"
	"github.com/perplexity-cli/perplexity-cli/internal/config"
)

var chatCmd = &cobra.Command{
	Use:   "chat [message]",
	Short: "Send a message to Perplexity AI",
	Long: `Send a message to Perplexity AI and get a response.
	
The message can be provided as arguments or piped from stdin.
Use --model to specify which model to use (default: sonar).`,
	Args: cobra.MinimumNArgs(0),
	RunE: runChatCommand,
}

func init() {
	rootCmd.AddCommand(chatCmd)
	
	chatCmd.Flags().String("model", "", "model to use for completion")
	chatCmd.Flags().String("system", "", "system message to set context")
	chatCmd.Flags().Float64("temperature", -1, "temperature for response randomness (0-2)")
	chatCmd.Flags().Int("max-tokens", -1, "maximum tokens in response")
	chatCmd.Flags().String("search-mode", "", "search mode (web|academic)")
	chatCmd.Flags().Bool("citations", false, "include citations in text output")
	chatCmd.Flags().Bool("images", false, "return images in search results")
	chatCmd.Flags().Bool("related", false, "return related questions")
	
	viper.BindPFlag("model", chatCmd.Flags().Lookup("model"))
	viper.BindPFlag("temperature", chatCmd.Flags().Lookup("temperature"))
	viper.BindPFlag("max_tokens", chatCmd.Flags().Lookup("max-tokens"))
}

func runChatCommand(cmd *cobra.Command, args []string) error {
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
	
	// Build request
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
	
	// Create client and make request
	client := api.NewClient(cfg.APIKey, time.Duration(cfg.Timeout)*time.Second)
	ctx := context.Background()
	
	resp, err := client.ChatCompletion(ctx, req)
	if err != nil {
		return handleAPIError(err)
	}
	
	// Format and display output
	return formatOutput(cfg, cmd, resp)
}

func buildMessages(cmd *cobra.Command, message string) []api.ChatMessage {
	messages := []api.ChatMessage{}
	
	// Add system message if provided
	if system, _ := cmd.Flags().GetString("system"); system != "" {
		messages = append(messages, api.ChatMessage{
			Role:    "system",
			Content: system,
		})
	}
	
	// Add user message
	messages = append(messages, api.ChatMessage{
		Role:    "user",
		Content: message,
	})
	
	return messages
}

func formatOutput(cfg *config.Config, cmd *cobra.Command, resp *api.ChatResponse) error {
	switch cfg.OutputFormat {
	case "json":
		return outputJSON(resp)
	case "text":
		return outputText(cmd, resp)
	default:
		return fmt.Errorf("unknown output format: %s", cfg.OutputFormat)
	}
}

func outputJSON(resp *api.ChatResponse) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(resp)
}

func outputText(cmd *cobra.Command, resp *api.ChatResponse) error {
	if len(resp.Choices) == 0 {
		return fmt.Errorf("no response received")
	}
	
	content := resp.Choices[0].Message.Content
	fmt.Print(content)
	
	// Add citations if requested and available
	citations, _ := cmd.Flags().GetBool("citations")
	if citations && len(resp.SearchResults) > 0 {
		fmt.Println("\n\nSources:")
		for i, result := range resp.SearchResults {
			fmt.Printf("%d. %s - %s\n", i+1, result.Title, result.URL)
		}
	}
	
	return nil
}

func getStringWithFallback(cmd *cobra.Command, flagName, fallback string) string {
	if flag := cmd.Flags().Lookup(flagName); flag.Changed {
		if val, err := cmd.Flags().GetString(flagName); err == nil && val != "" {
			return val
		}
	}
	return fallback
}

func handleAPIError(err error) error {
	if apiErr, ok := err.(*api.APIError); ok {
		switch apiErr.StatusCode {
		case 401:
			return fmt.Errorf("authentication failed: check your API key")
		case 429:
			return fmt.Errorf("rate limit exceeded: please wait before making more requests")
		case 400:
			return fmt.Errorf("invalid request: %s", apiErr.Message)
		default:
			return fmt.Errorf("API error: %s", apiErr.Message)
		}
	}
	return err
}