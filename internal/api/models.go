package api

// Chat Completions
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model                    string            `json:"model"`
	Messages                 []ChatMessage     `json:"messages"`
	SearchMode               string            `json:"search_mode,omitempty"`
	MaxTokens                int               `json:"max_tokens,omitempty"`
	Temperature              float64           `json:"temperature,omitempty"`
	TopP                     float64           `json:"top_p,omitempty"`
	TopK                     int               `json:"top_k,omitempty"`
	Stream                   bool              `json:"stream,omitempty"`
	ReturnImages             bool              `json:"return_images,omitempty"`
	ReturnRelatedQuestions   bool              `json:"return_related_questions,omitempty"`
	SearchDomainFilter       []string          `json:"search_domain_filter,omitempty"`
	// Additional fields as needed
}

type Usage struct {
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
	TotalTokens      int    `json:"total_tokens"`
	SearchQueries    int    `json:"num_search_queries,omitempty"`
	CitationTokens   int    `json:"citation_tokens,omitempty"`
}

type Choice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type SearchResult struct {
	Title string    `json:"title"`
	URL   string    `json:"url"`
	Date  *string   `json:"date"`
}

type ChatResponse struct {
	ID            string          `json:"id"`
	Model         string          `json:"model"`
	Created       int64           `json:"created"`
	Usage         Usage           `json:"usage"`
	Object        string          `json:"object"`
	Choices       []Choice        `json:"choices"`
	SearchResults []SearchResult  `json:"search_results,omitempty"`
}

// Async API types
type AsyncRequest struct {
	Request ChatRequest `json:"request"`
}

type AsyncStatus string

const (
	StatusCreated    AsyncStatus = "CREATED"
	StatusInProgress AsyncStatus = "IN_PROGRESS"
	StatusCompleted  AsyncStatus = "COMPLETED"
	StatusFailed     AsyncStatus = "FAILED"
)

type AsyncResponse struct {
	ID          string        `json:"id"`
	Model       string        `json:"model"`
	CreatedAt   int64         `json:"created_at"`
	StartedAt   *int64        `json:"started_at"`
	CompletedAt *int64        `json:"completed_at"`
	FailedAt    *int64        `json:"failed_at"`
	Status      AsyncStatus   `json:"status"`
	Response    *ChatResponse `json:"response,omitempty"`
	ErrorMsg    string        `json:"error_message,omitempty"`
}

type AsyncListResponse struct {
	NextToken string               `json:"next_token,omitempty"`
	Requests  []AsyncResponseSummary `json:"requests"`
}

type AsyncResponseSummary struct {
	ID          string      `json:"id"`
	Model       string      `json:"model"`
	CreatedAt   int64       `json:"created_at"`
	StartedAt   *int64      `json:"started_at"`
	CompletedAt *int64      `json:"completed_at"`
	FailedAt    *int64      `json:"failed_at"`
	Status      AsyncStatus `json:"status"`
}