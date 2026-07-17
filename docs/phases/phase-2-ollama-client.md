# Phase 2: Ollama Client & Model Management

> Go client for Ollama API. Model lifecycle (pull, list, load, generate, chat).

## Goals

- Full Ollama REST API client in Go
- Model management (pull, list, delete, show)
- Chat/generate with streaming support
- Health check + auto-start daemon
- Thinking mode + multimodal image input

## Tasks

### 2.1 Ollama Client (`internal/ollama/`)

- [ ] `client.go` — HTTP client, base URL config, timeout, retry
- [ ] `chat.go` — `/api/chat` with streaming (SSE/chunked JSON)
- [ ] `generate.go` — `/api/generate` with streaming
- [ ] `models.go` — `/api/tags` (list), `/api/show` (model info), `/api/pull`, `/api/delete`
- [ ] `embeddings.go` — `/api/embed` (for future RAG)
- [ ] `health.go` — Health check, wait-for-ready with backoff
- [ ] `stream.go` — Streaming response parser (JSON lines → channel of events)
- [ ] `types.go` — Request/response structs matching Ollama API

### 2.2 Ollama Daemon Manager (`internal/ollama/`)

- [ ] `daemon.go` — Start/stop Ollama process, OpenRC service integration
- [ ] `autostart.go` — Ensure Ollama running before first request
- [ ] Model preload: pull model on first boot if not cached on USB

### 2.3 Streaming Protocol

Ollama streams JSON lines:

```json
{"model":"gemma4:e2b","message":{"role":"assistant","content":"Hello"},"done":false}
{"model":"gemma4:e2b","message":{"role":"assistant","content":" world"},"done":false}
{"model":"gemma4:e2b","message":{"role":"assistant","content":""},"done":true,"total_duration":1234567}
```

Map to Go channel:

```go
type StreamEvent struct {
    Content    string
    ToolCall   *ToolCall
    Done       bool
    Thinking   string   // thinking/reasoning content
    Duration   time.Duration
}

func (c *Client) ChatStream(ctx context.Context, req ChatRequest) <-chan StreamEvent
```

### 2.4 Thinking Mode Integration

- Detect `<|think|>` / `<|channel>thought` tokens in stream
- Separate thinking content from answer content
- Emit distinct events: `StreamEvent{Thinking: "..."}` vs `StreamEvent{Content: "..."}`

### 2.5 Multimodal (Image Input)

- Base64 encode images in message content
- Ollama format: `{"role":"user","content":"describe this","images":["base64..."]}`
- Support image paths → auto base64 + resize if needed

## Ollama API Endpoints Used

| Endpoint | Method | Purpose |
|---|---|---|
| `/api/chat` | POST | Chat with messages (streaming) |
| `/api/generate` | POST | Single prompt generation |
| `/api/tags` | GET | List available models |
| `/api/show` | POST | Model details (template, params) |
| `/api/pull` | POST | Download model |
| `/api/delete` | POST | Remove model |
| `/api/embed` | POST | Generate embeddings |

## Acceptance Criteria

- Client connects to local Ollama, streams chat responses
- Thinking content separated from answer content
- Image input works (describe a PNG)
- Model pull shows progress
- Auto-starts Ollama if not running
- All tests pass with mock HTTP server

## Dependencies

- Phase 0 (scaffolding)

## Estimated Effort

~4-5 days
