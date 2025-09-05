package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_ChatCompletion(t *testing.T) {
	tests := []struct {
		name           string
		request        ChatRequest
		mockResponse   string
		mockStatusCode int
		wantErr        bool
		errorType      string
	}{
		{
			name: "successful request",
			request: ChatRequest{
				Model: "sonar",
				Messages: []ChatMessage{
					{Role: "user", Content: "test query"},
				},
			},
			mockResponse: `{
				"id": "test-id",
				"model": "sonar", 
				"created": 1704067200,
				"usage": {"prompt_tokens": 10, "completion_tokens": 20, "total_tokens": 30},
				"object": "chat.completion",
				"choices": [{
					"index": 0,
					"message": {"role": "assistant", "content": "test response"},
					"finish_reason": "stop"
				}]
			}`,
			mockStatusCode: 200,
			wantErr:        false,
		},
		{
			name: "api error",
			request: ChatRequest{
				Model: "invalid-model",
				Messages: []ChatMessage{
					{Role: "user", Content: "test"},
				},
			},
			mockResponse: `{
				"error": {
					"message": "Invalid model specified",
					"type": "invalid_request_error"
				}
			}`,
			mockStatusCode: 400,
			wantErr:        true,
			errorType:      "*api.APIError",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "POST", r.Method)
				assert.Equal(t, "/chat/completions", r.URL.Path)
				assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

				w.WriteHeader(tt.mockStatusCode)
				w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := NewClient("test-key", 10*time.Second)
			client.baseURL = server.URL

			resp, err := client.ChatCompletion(context.Background(), tt.request)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errorType != "" {
					assert.IsType(t, &APIError{}, err)
				}
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, resp)
				assert.Equal(t, "test-id", resp.ID)
				assert.Equal(t, "sonar", resp.Model)
				assert.Len(t, resp.Choices, 1)
				assert.Equal(t, "test response", resp.Choices[0].Message.Content)
			}
		})
	}
}

func TestClient_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second) // Longer than client timeout
		w.WriteHeader(200)
	}))
	defer server.Close()

	client := NewClient("test-key", 1*time.Second)
	client.baseURL = server.URL

	req := ChatRequest{
		Model:    "sonar",
		Messages: []ChatMessage{{Role: "user", Content: "test"}},
	}

	_, err := client.ChatCompletion(context.Background(), req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context deadline exceeded")
}

func TestClient_CreateAsyncChatCompletion(t *testing.T) {
	mockResponse := `{
		"id": "async-test-id",
		"model": "sonar",
		"created_at": 1704067200,
		"status": "CREATED"
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/async/chat/completions", r.URL.Path)
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))

		w.WriteHeader(200)
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := NewClient("test-key", 10*time.Second)
	client.baseURL = server.URL

	req := ChatRequest{
		Model:    "sonar",
		Messages: []ChatMessage{{Role: "user", Content: "test async"}},
	}

	resp, err := client.CreateAsyncChatCompletion(context.Background(), req)

	assert.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "async-test-id", resp.ID)
	assert.Equal(t, "sonar", resp.Model)
	assert.Equal(t, StatusCreated, resp.Status)
}

func TestClient_ListAsyncChatCompletions(t *testing.T) {
	mockResponse := `{
		"next_token": "next-page-token",
		"requests": [{
			"id": "req-1",
			"model": "sonar",
			"created_at": 1704067200,
			"status": "COMPLETED"
		}]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/async/chat/completions", r.URL.Path)
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))

		// Check query parameters
		assert.Equal(t, "20", r.URL.Query().Get("limit"))
		assert.Equal(t, "some-token", r.URL.Query().Get("next_token"))

		w.WriteHeader(200)
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := NewClient("test-key", 10*time.Second)
	client.baseURL = server.URL

	resp, err := client.ListAsyncChatCompletions(context.Background(), 20, "some-token")

	assert.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "next-page-token", resp.NextToken)
	assert.Len(t, resp.Requests, 1)
	assert.Equal(t, "req-1", resp.Requests[0].ID)
	assert.Equal(t, StatusCompleted, resp.Requests[0].Status)
}

func TestClient_GetAsyncChatCompletion(t *testing.T) {
	mockResponse := `{
		"id": "async-get-test-id",
		"model": "sonar",
		"created_at": 1704067200,
		"completed_at": 1704067300,
		"status": "COMPLETED",
		"response": {
			"id": "chat-resp-id",
			"model": "sonar",
			"created": 1704067300,
			"usage": {"prompt_tokens": 10, "completion_tokens": 20, "total_tokens": 30},
			"object": "chat.completion",
			"choices": [{
				"index": 0,
				"message": {"role": "assistant", "content": "async test response"},
				"finish_reason": "stop"
			}]
		}
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/async/chat/completions/test-request-id", r.URL.Path)
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))

		w.WriteHeader(200)
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := NewClient("test-key", 10*time.Second)
	client.baseURL = server.URL

	resp, err := client.GetAsyncChatCompletion(context.Background(), "test-request-id")

	assert.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "async-get-test-id", resp.ID)
	assert.Equal(t, "sonar", resp.Model)
	assert.Equal(t, StatusCompleted, resp.Status)
	require.NotNil(t, resp.Response)
	assert.Equal(t, "async test response", resp.Response.Choices[0].Message.Content)
}