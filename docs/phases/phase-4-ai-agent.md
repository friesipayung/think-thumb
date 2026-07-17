# Phase 4: AI Agent

> Core AI agent with tool system, session management, streaming chat UI. Reference: OpenCode architecture.

## Goals

- Streaming chat interface in TUI
- Tool system (file read/write, shell, search, etc.)
- Session management (history, context)
- Thinking/reasoning display
- Multimodal image input from file preview

## Tasks

### 4.1 Tool System (`internal/agent/tools/`)

Reference OpenCode pattern: each tool = `{ name, description, input_schema, execute }`

- [ ] `registry.go` — ToolRegistry: register, list, materialize for LLM
- [ ] `tool.go` — `Tool` interface:

```go
type Tool struct {
    Name        string
    Description string
    InputSchema map[string]any  // JSON Schema
    Execute     func(ctx context.Context, input map[string]any, execCtx ExecContext) (ToolResult, error)
    FormatForLLM func(input, output any) string  // format for model context
}

type ExecContext struct {
    SessionID string
    WorkDir   string
    CWD       string
}

type ToolResult struct {
    Content string
    IsError bool
    Metadata map[string]any
}
```

- [ ] `permission.go` — Permission system (ask user before destructive ops)

### 4.2 Built-in Tools

| Tool | File | Description |
|---|---|---|
| `bash` | `bash.go` | Execute shell commands (timeout, cwd, output capture) |
| `read` | `read.go` | Read files, list directories |
| `write` | `write.go` | Write/create files (with confirmation) |
| `edit` | `edit.go` | Edit files (fuzzy match + replace) |
| `glob` | `glob.go` | File glob search |
| `grep` | `grep.go` | Content search (ripgrep wrapper) |
| `question` | `question.go` | Ask user a question |
| `webfetch` | `webfetch.go` | Fetch URL content |
| `preview` | `preview.go` | Generate file preview (text/image/pdf) |

- [ ] Implement each tool with proper error handling
- [ ] `bash.go` — PTY management, timeout, output truncation
- [ ] `read.go` — Line ranges, binary detection, image detection
- [ ] `edit.go` — Fuzzy match algorithm (reuse from OpenCode pattern)
- [ ] `write.go` — Confirmation dialog before write
- [ ] `permission.go` — Destructive ops require user approval

### 4.3 Session Manager (`internal/agent/session/`)

- [ ] `session.go` — Session struct (ID, messages, created_at)
- [ ] `store.go` — SQLite persistence (messages, tool calls, results)
- [ ] `history.go` — Load/restore session from DB
- [ ] `compaction.go` — Context window management (summarize old messages when approaching limit)
- [ ] `context.go` — Build context for LLM (system prompt + history + tools)

### 4.4 Agent Runner (`internal/agent/`)

- [ ] `runner.go` — Main agent loop:

```
1. User input → Message
2. Build context (system prompt + history + tool defs)
3. Call Ollama ChatStream
4. Stream response to TUI
5. If tool calls detected:
   a. Execute tools (with permission checks)
   b. Append tool results to history
   c. Continue generation (go to step 3)
6. If done → show final response
```

- [ ] `system.go` — System prompt template (inject CWD, date, capabilities)
- [ ] `loop.go` — Tool call settlement loop

### 4.5 Agent TUI View (`internal/tui/views/agent/`)

- [ ] `model.go` — Chat view model
- [ ] `messages.go` — Message rendering (user, assistant, tool, thinking)
- [ ] `streaming.go` — Streaming token display (typewriter effect)
- [ ] `thinking.go` — Collapsible thinking/reasoning block
- [ ] `tooloutput.go` — Tool execution output rendering
- [ ] `viewport.go` — Scrollable message viewport (bubbles/viewport)
- [ ] `input.go` — Input field with slash command detection
- [ ] `commands.go` — Slash command parser (`/help`, `/clear`, `/model`, etc.)

### 4.6 Markdown Rendering

- [ ] Use `glamour` (Charm) for markdown in chat responses
- [ ] Code block syntax highlighting via `chroma`
- [ ] Table rendering in terminal

### 4.7 Slash Commands

| Command | Action |
|---|---|
| `/help` | Show available commands |
| `/clear` | Clear conversation |
| `/model` | Switch model |
| `/thinking on|off` | Toggle thinking display |
| `/context` | Show context usage |
| `/save` | Save conversation |
| `/load` | Load conversation |
| `/export` | Export to markdown |

## Architecture (Agent Loop)

```
User Input
    │
    ▼
┌──────────────┐
│ Session Store │ ←── SQLite
└──────┬───────┘
       │
       ▼
┌──────────────┐     ┌───────────────┐
│ Context      │────▶│ Ollama Client  │
│ Builder      │     │ (ChatStream)  │
└──────────────┘     └───────┬───────┘
                             │
                    ┌────────▼────────┐
                    │ Stream Events    │
                    │ (text/think/     │
                    │  tool_call)      │
                    └────────┬────────┘
                             │
              ┌──────────────┼──────────────┐
              ▼              ▼              ▼
        Text Tokens    Thinking       Tool Calls
              │              │              │
              ▼              ▼              ▼
        Render to     Render to      Execute Tool
        TUI           collapsible    (with permission)
                      block               │
                                          ▼
                                   Append result
                                   to session
                                          │
                                          ▼
                                   Continue loop ──▶ Back to Ollama
```

## Acceptance Criteria

- Chat with Gemma 4 E2B via Ollama works
- Streaming tokens display in real-time
- Thinking blocks appear collapsible
- Tool calls execute (bash, read, write, edit, glob, grep)
- Permission dialog appears before destructive operations
- Session persists across TUI restarts
- Slash commands work

## Dependencies

- Phase 0 (scaffolding)
- Phase 2 (ollama client)
- Phase 3 (TUI shell)

## Estimated Effort

~10-12 days (largest phase)
