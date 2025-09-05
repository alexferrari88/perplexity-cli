package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

type APIError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Type       string `json:"type"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (%d): %s", e.StatusCode, e.Message)
}

func NewClient(apiKey string, timeout time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSHandshakeTimeout: 5 * time.Second,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		baseURL: "https://api.perplexity.ai",
		apiKey:  apiKey,
	}
}

func (c *Client) ChatCompletion(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	endpoint := "/chat/completions"
	
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}
	
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	
	if resp.StatusCode != http.StatusOK {
		var apiErr APIError
		json.Unmarshal(respBody, &apiErr)
		apiErr.StatusCode = resp.StatusCode
		return nil, &apiErr
	}
	
	var chatResp ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}
	
	return &chatResp, nil
}

func (c *Client) CreateAsyncChatCompletion(ctx context.Context, req ChatRequest) (*AsyncResponse, error) {
	endpoint := "/async/chat/completions"
	asyncReq := AsyncRequest{Request: req}
	
	body, err := json.Marshal(asyncReq)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}
	
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	
	if resp.StatusCode != http.StatusOK {
		var apiErr APIError
		json.Unmarshal(respBody, &apiErr)
		apiErr.StatusCode = resp.StatusCode
		return nil, &apiErr
	}
	
	var asyncResp AsyncResponse
	if err := json.Unmarshal(respBody, &asyncResp); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}
	
	return &asyncResp, nil
}

func (c *Client) ListAsyncChatCompletions(ctx context.Context, limit int, nextToken string) (*AsyncListResponse, error) {
	endpoint := "/async/chat/completions"
	
	// Build query parameters
	params := url.Values{}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if nextToken != "" {
		params.Set("next_token", nextToken)
	}
	
	requestURL := c.baseURL + endpoint
	if len(params) > 0 {
		requestURL += "?" + params.Encode()
	}
	
	httpReq, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	
	if resp.StatusCode != http.StatusOK {
		var apiErr APIError
		json.Unmarshal(respBody, &apiErr)
		apiErr.StatusCode = resp.StatusCode
		return nil, &apiErr
	}
	
	var listResp AsyncListResponse
	if err := json.Unmarshal(respBody, &listResp); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}
	
	return &listResp, nil
}

func (c *Client) GetAsyncChatCompletion(ctx context.Context, requestID string) (*AsyncResponse, error) {
	endpoint := fmt.Sprintf("/async/chat/completions/%s", requestID)
	
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	
	if resp.StatusCode != http.StatusOK {
		var apiErr APIError
		json.Unmarshal(respBody, &apiErr)
		apiErr.StatusCode = resp.StatusCode
		return nil, &apiErr
	}
	
	var asyncResp AsyncResponse
	if err := json.Unmarshal(respBody, &asyncResp); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}
	
	return &asyncResp, nil
}