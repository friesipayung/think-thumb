package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client communicates with an Ollama server via its REST API.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a new Ollama client.
func NewClient(host string) *Client {
	return &Client{
		BaseURL:    "http://" + host,
		HTTPClient: &http.Client{Timeout: 300 * time.Second},
	}
}

// NewClientWithURL creates a client with a full base URL (for testing).
func NewClientWithURL(baseURL string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		HTTPClient: &http.Client{Timeout: 300 * time.Second},
	}
}

// --- Request/Response types ---

// ChatRequest is a chat completion request.
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Tools    []ToolDef `json:"tools,omitempty"`
	Options  *Options  `json:"options,omitempty"`
}

// ChatResponse is a non-streaming chat response.
type ChatResponse struct {
	Model     string  `json:"model"`
	Message   Message `json:"message"`
	Done      bool    `json:"done"`
	TotalTime int64   `json:"total_duration"`
}

// GenerateRequest is a generate request.
type GenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
	System string `json:"system,omitempty"`
}

// GenerateResponse is a non-streaming generate response.
type GenerateResponse struct {
	Model    string `json:"model"`
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

// Model represents an available model.
type Model struct {
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	ModifiedAt string `json:"modified_at"`
}

// TagsResponse is the response from /api/tags.
type TagsResponse struct {
	Models []Model `json:"models"`
}

// PullRequest is a model pull request.
type PullRequest struct {
	Name   string `json:"name"`
	Stream bool   `json:"stream"`
}

// PullProgress is a streaming pull progress event.
type PullProgress struct {
	Status    string `json:"status"`
	Total     int64  `json:"total"`
	Completed int64  `json:"completed"`
}

// StreamEvent represents one chunk from Ollama streaming.
type StreamEvent struct {
	Model     string
	Content   string
	Thinking  string
	ToolCalls []ToolCall
	Done      bool
	Stats     StreamStats
}

// StreamStats contains inference statistics.
type StreamStats struct {
	TotalDuration   time.Duration
	EvalDuration    time.Duration
	EvalCount       int
	PromptEvalCount int
}

// --- API Methods ---

// Chat sends a non-streaming chat request.
func (c *Client) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	req.Stream = false
	body, err := c.doJSON(ctx, http.MethodPost, "/api/chat", req)
	if err != nil {
		return nil, err
	}
	var resp ChatResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode chat response: %w", err)
	}
	return &resp, nil
}

// Generate sends a non-streaming generate request.
func (c *Client) Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error) {
	req.Stream = false
	body, err := c.doJSON(ctx, http.MethodPost, "/api/generate", req)
	if err != nil {
		return nil, err
	}
	var resp GenerateResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode generate response: %w", err)
	}
	return &resp, nil
}

// ListModels returns available models.
func (c *Client) ListModels(ctx context.Context) ([]Model, error) {
	body, err := c.doJSON(ctx, http.MethodGet, "/api/tags", nil)
	if err != nil {
		return nil, err
	}
	var resp TagsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode tags response: %w", err)
	}
	return resp.Models, nil
}

// PullModel downloads a model with progress callback.
func (c *Client) PullModel(ctx context.Context, name string, onProgress func(PullProgress)) error {
	req := PullRequest{Name: name, Stream: true}
	return c.streamJSON(ctx, http.MethodPost, "/api/pull", req, func(data []byte) error {
		var prog PullProgress
		if err := json.Unmarshal(data, &prog); err != nil {
			return nil // skip malformed events
		}
		if onProgress != nil {
			onProgress(prog)
		}
		return nil
	})
}

// ChatStream returns a channel that emits StreamEvents.
func (c *Client) ChatStream(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	req.Stream = true
	ch := make(chan StreamEvent, 64)

	go func() {
		defer close(ch)
		_ = c.streamJSON(ctx, http.MethodPost, "/api/chat", req, func(data []byte) error {
			var raw struct {
				Model     string  `json:"model"`
				Message   Message `json:"message"`
				Done      bool    `json:"done"`
				TotalDur  int64   `json:"total_duration"`
				EvalDur   int64   `json:"eval_duration"`
				EvalCount int     `json:"eval_count"`
				PromptCnt int     `json:"prompt_eval_count"`
			}
			if err := json.Unmarshal(data, &raw); err != nil {
				return nil
			}

			evt := StreamEvent{
				Model:     raw.Model,
				Done:      raw.Done,
				ToolCalls: raw.Message.ToolCalls,
				Stats: StreamStats{
					TotalDuration:   time.Duration(raw.TotalDur),
					EvalDuration:    time.Duration(raw.EvalDur),
					EvalCount:       raw.EvalCount,
					PromptEvalCount: raw.PromptCnt,
				},
			}

			// Parse thinking vs content
			evt.Thinking, evt.Content = parseThinking(raw.Message.Content)

			select {
			case ch <- evt:
			case <-ctx.Done():
				return ctx.Err()
			}
			return nil
		})
	}()

	return ch, nil
}

// IsHealthy checks if the Ollama server is reachable.
func (c *Client) IsHealthy(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/", nil)
	if err != nil {
		return false
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// --- Helpers ---

func (c *Client) doJSON(ctx context.Context, method, path string, payload any) ([]byte, error) {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, &OllamaError{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("ollama API error %d: %s", resp.StatusCode, string(data)),
		}
	}

	return data, nil
}

func (c *Client) streamJSON(ctx context.Context, method, path string, payload any, onEvent func([]byte) error) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return &OllamaError{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("ollama API error %d: %s", resp.StatusCode, string(body)),
		}
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		if err := onEvent(line); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// parseThinking separates thinking content from final content.
// Format: <|channel|>analysis<|message|>...thinking...<|end|>...<|channel|>final<|message|>answer
func parseThinking(raw string) (thinking, content string) {
	// Simple parse: if no markers, it's all content
	if !strings.Contains(raw, "<|channel|>") {
		return "", raw
	}

	parts := strings.Split(raw, "<|channel|>")
	for _, part := range parts {
		channelEnd := strings.Index(part, "<|message|>")
		if channelEnd < 0 {
			continue
		}
		channel := strings.TrimSpace(part[:channelEnd])
		msgStart := channelEnd + len("<|message|>")
		msgEnd := strings.Index(part[msgStart:], "<|end|>")
		var msg string
		if msgEnd >= 0 {
			msg = part[msgStart : msgStart+msgEnd]
		} else {
			msg = part[msgStart:]
		}

		switch channel {
		case "analysis":
			thinking += msg
		case "final":
			content += msg
		}
	}

	if thinking == "" && content == "" {
		return "", raw
	}
	return thinking, content
}
