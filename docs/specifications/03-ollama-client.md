# Specification: Ollama Client

> Component: `internal/ollama/`
> Phase: 2
> Go client for Ollama REST API with streaming support

## Purpose

Manage Ollama daemon lifecycle and provide streaming chat/generate API.

## API Endpoints

| Endpoint | Method | Struct | Purpose |
|---|---|---|---|
| `/api/chat` | POST | `ChatRequest` → `ChatResponse` | Multi-turn chat with tools |
| `/api/generate` | POST | `GenerateRequest` → `GenerateResponse` | Single prompt |
| `/api/tags` | GET | `TagsResponse` | List models |
| `/api/show` | POST | `ShowRequest` → `ShowResponse` | Model info |
| `/api/pull` | POST | `PullRequest` → `PullProgress` | Download model (streaming) |
| `/api/delete` | POST | `DeleteRequest` | Remove model |
| `/api/embed` | POST | `EmbedRequest` → `EmbedResponse` | Embeddings |

## Core Types

```go
type Client struct {
    BaseURL    string        // "http://127.0.0.1:11434"
    HTTPClient *http.Client
}

type ChatRequest struct {
    Model    string    `json:"model"`
    Messages []Message `json:"messages"`
    Stream   bool      `json:"stream"`
    Tools    []ToolDef `json:"tools,omitempty"`
    Options  *Options  `json:"options,omitempty"`
    Images   []string  `json:"images,omitempty"` // base64 for multimodal
}

type Message struct {
    Role       string     `json:"role"`       // "system", "user", "assistant", "tool"
    Content    string     `json:"content"`
    Images     []string   `json:"images,omitempty"`
    ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
    ToolCallID string     `json:"tool_call_id,omitempty"`
}

type ToolDef struct {
    Type     string            `json:"type"`     // "function"
    Function ToolFunction      `json:"function"`
}

type ToolFunction struct {
        Name        string         `json:"name"`
        Description string         `json:"description"`
        Parameters  map[string]any `json:"parameters"` // JSON Schema
}

type Options struct {
    Temperature *float64 `json:"temperature,omitempty"`
    TopP        *float64 `json:"top_p,omitempty"`
    TopK        *int     `json:"top_k,omitempty"`
    NumCtx      *int     `json:"num_ctx,omitempty"`
    NumGPU      *int     `json:"num_gpu,omitempty"`
    NumThread   *int     `json:"num_thread,omitempty"`
}
```

## Streaming

```go
// StreamEvent represents one chunk from Ollama streaming
type StreamEvent struct {
    Model     string
    Content   string       // text delta
    Thinking  string       // thinking/reasoning delta
    ToolCalls []ToolCall   // tool calls (complete, not delta)
    Done      bool
    Stats     StreamStats
}

type StreamStats struct {
    TotalDuration   time.Duration
    EvalDuration    time.Duration
    EvalCount       int       // tokens generated
    PromptEvalCount int       // tokens in prompt
}

// ChatStream returns a channel that emits StreamEvents
func (c *Client) ChatStream(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error)
```

## Thinking Mode Detection

Ollama returns thinking in `message.content` with special markers:

```
<|channel|>analysis<|message|>Let me think about this...<|end|><|start|>assistant<|channel|>final<|message|>The answer is...
```

Parse logic:
1. Split on `<|channel|>` markers
2. `analysis` channel → thinking content
3. `final` channel → answer content
4. Emit as separate `StreamEvent.Thinking` vs `StreamEvent.Content`

## Daemon Management

```go
type Daemon struct {
    BinaryPath string  // "/usr/bin/ollama"
    Host       string  // "127.0.0.1:11434"
    ModelsDir  string  // "/opt/models"
}

func (d *Daemon) Start(ctx context.Context) error     // start process
func (d *Daemon) Stop(ctx context.Context) error       // graceful stop
func (d *Daemon) IsRunning() bool                      // health check
func (d *Daemon) WaitReady(ctx context.Context) error  // poll until ready
```

## Error Types

```go
type OllamaError struct {
    StatusCode int
    Message    string
}

// Common errors
var (
    ErrModelNotFound   = errors.New("model not found")
    ErrDaemonNotRunning = errors.New("ollama daemon not running")
    ErrRequestTimeout  = errors.New("request timed out")
)
```
