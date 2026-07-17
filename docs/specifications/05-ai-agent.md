# Specification: AI Agent

> Component: `internal/agent/`
> Phase: 4
> Core AI agent with tool execution loop

## Purpose

Provide an AI assistant that can chat, execute tools, read/write files, and run commands — all within the TUI.

## Architecture

```
User Input → Session → Context Builder → Ollama ChatStream
                                      ↓
                              Stream Events
                              ┌───────┼───────┐
                              ↓       ↓       ↓
                           Text   Thinking  ToolCall
                              ↓       ↓       ↓
                           TUI    TUI     Tool
                           Render Render  Execute
                                           ↓
                                       ToolResult → Append to Session → Loop
```

## Agent Runner

```go
type Runner struct {
    ollama   *ollama.Client
    session  *session.Store
    tools    *tools.Registry
    config   *config.Config
    eventCh  chan AgentEvent  // events for TUI
}

type AgentEvent struct {
    Type      AgentEventType
    Content   string          // text delta or thinking delta
    ToolCall  *ToolCallEvent
    Error     error
    Done      bool
}

type AgentEventType int
const (
    EventTextDelta AgentEventType = iota
    EventThinkingDelta
    EventToolCallStart
    EventToolCallResult
    EventDone
    EventError
)

func (r *Runner) Run(ctx context.Context, userMsg string) (<-chan AgentEvent, error)
```

## Session Store

```go
type Store struct {
    db *sql.DB  // SQLite
}

// Schema
CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    title TEXT
);

CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id TEXT REFERENCES sessions(id),
    role TEXT NOT NULL,       -- user/assistant/system/tool
    content TEXT NOT NULL,
    thinking TEXT,            -- thinking content (if any)
    tool_calls TEXT,          -- JSON array of tool calls
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## Context Building

```go
func (r *Runner) buildContext(sessionID string) ([]ollama.Message, []ollama.ToolDef, error) {
    // 1. System prompt (inject CWD, date, capabilities)
    // 2. Load session history
    // 3. If history too long → compact (summarize old messages)
    // 4. Add current user message
    // 5. Materialize tool definitions
    return messages, toolDefs, nil
}
```

System prompt template:

```
You are Think-Thumb, an AI assistant running on a bootable USB drive.
Current directory: {{.CWD}}
Date: {{.Date}}
Hardware: {{.CPU}} / {{.RAM}}GB RAM / {{.GPU}}
Model: {{.ModelName}} ({{.Quant}})
Thinking: {{if .Thinking}}enabled{{else}}disabled{{end}}

You have access to tools. Use them to help the user.
When editing files, always show the diff before applying.
When running commands, explain what you're doing.
```

## Thinking Mode

When enabled, the agent separates thinking from answer:

```go
// Parse Ollama thinking markers
func parseThinking(content string) (thinking string, answer string) {
    // <|channel|>analysis<|message|>...<|end|> → thinking
    // <|channel|>final<|message|>... → answer
}
```

TUI renders thinking in a collapsible block:

```
  ┌─ 💭 Thinking ─────────────────────┐ ▸
  │ Let me analyze this code...        │
  │ The function has a potential...    │
  └────────────────────────────────────┘
  
  Here's my analysis of your code...
```

## Multimodal Support

```go
// User can send images via:
// 1. File path in message: /preview photo.jpg → describe this
// 2. Agent preview tool returns image path
// 3. Direct image attachment in input

func encodeImage(path string) (base64 string, error) {
    // Read file, base64 encode
    // Ollama expects raw base64 in message.images[]
}

func (r *Runner) RunWithImage(ctx context.Context, msg string, imgPaths []string) (<-chan AgentEvent, error) {
    // Encode images, add to message, stream
}
```

## Slash Commands

```go
var SlashCommands = map[string]SlashHandler{
    "/help":     cmdHelp,
    "/clear":    cmdClear,
    "/model":    cmdModel,
    "/thinking": cmdThinking,
    "/context":  cmdContext,
    "/save":     cmdSave,
    "/load":     cmdLoad,
    "/export":   cmdExport,
    "/compact":  cmdCompact,
}
```
