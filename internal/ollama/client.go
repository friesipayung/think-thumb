// Package ollama provides a client for the Ollama LLM inference server.
package ollama

import "context"

// Client communicates with an Ollama server via its REST API.
type Client struct {
	baseURL string
}

// NewClient creates a new Ollama client.
func NewClient(host string) *Client {
	return &Client{baseURL: "http://" + host}
}

// Model represents an available model.
type Model struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Modified string `json:"modified_at"`
}

// GenerateRequest is a request to generate text.
type GenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// GenerateResponse is a response from text generation.
type GenerateResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

// ChatRequest is a chat completion request.
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

// Message represents a chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse is a chat completion response.
type ChatResponse struct {
	Message Message `json:"message"`
	Done    bool    `json:"done"`
}

// ListModels returns available models.
func (c *Client) ListModels(ctx context.Context) ([]Model, error) {
	// TODO: implement GET /api/tags
	return nil, nil
}

// Generate sends a generate request.
func (c *Client) Generate(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error) {
	// TODO: implement POST /api/generate
	return nil, nil
}

// Chat sends a chat request.
func (c *Client) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	// TODO: implement POST /api/chat
	return nil, nil
}

// PullModel downloads a model.
func (c *Client) PullModel(ctx context.Context, name string) error {
	// TODO: implement POST /api/pull
	return nil
}

// IsHealthy checks if Ollama server is reachable.
func (c *Client) IsHealthy(ctx context.Context) bool {
	// TODO: implement GET /
	return false
}
