# Specification: Tool System

> Component: `internal/agent/tools/`
> Phase: 4
> Agent tool registry and built-in tools (reference: OpenCode)

## Purpose

Provide tools that the AI agent can invoke to interact with the system.

## Tool Interface

```go
type Tool struct {
    Name        string
    Description string
    InputSchema map[string]any  // JSON Schema for LLM
    Execute     ExecuteFunc
    Permission  PermissionLevel
}

type ExecuteFunc func(ctx context.Context, input map[string]any, execCtx ExecContext) (Result, error)

type ExecContext struct {
    SessionID  string
    CWD        string
    WorkDir    string
    User       string
}

type Result struct {
    Content  string
    IsError  bool
    Metadata map[string]any
}

type PermissionLevel int
const (
    PermNone     PermissionLevel = iota  // safe, no confirmation
    PermRead                              // read-only access
    PermWrite                             // write access, confirm once
    PermDestructive                       // delete/move, confirm each
    PermExecute                           // shell execution, confirm each
)
```

## Tool Registry

```go
type Registry struct {
    tools map[string]Tool
}

func NewRegistry() *Registry
func (r *Registry) Register(t Tool)
func (r *Registry) Get(name string) (Tool, bool)
func (r *Registry) List() []Tool
func (r *Registry) Materialize() []ollama.ToolDef  // for LLM
func (r *Registry) Execute(ctx context.Context, name string, input map[string]any, execCtx ExecContext) (Result, error)
```

## Built-in Tools

### bash

```json
{
  "name": "bash",
  "description": "Execute a shell command and return output",
  "parameters": {
    "type": "object",
    "properties": {
      "command": {"type": "string", "description": "Shell command to execute"},
      "timeout": {"type": "integer", "description": "Timeout in seconds (default 30)"},
      "workdir": {"type": "string", "description": "Working directory"}
    },
    "required": ["command"]
  }
}
```

Implementation:
- `exec.CommandContext("sh", "-c", command)`
- Capture stdout + stderr (combined)
- Timeout via context cancellation
- Max output: 50KB (truncate if longer)
- Permission: `PermExecute`

### read

```json
{
  "name": "read",
  "description": "Read file contents or list directory",
  "parameters": {
    "properties": {
      "path": {"type": "string"},
      "offset": {"type": "integer", "description": "Line offset (1-indexed)"},
      "limit": {"type": "integer", "description": "Max lines (default 500)"}
    },
    "required": ["path"]
  }
}
```

### write

```json
{
  "name": "write",
  "description": "Write content to a file (creates or overwrites)",
  "parameters": {
    "properties": {
      "path": {"type": "string"},
      "content": {"type": "string"}
    },
    "required": ["path", "content"]
  }
}
```

Permission: `PermWrite` (confirm before write)

### edit

```json
{
  "name": "edit",
  "description": "Edit a file by replacing old_string with new_string",
  "parameters": {
    "properties": {
      "path": {"type": "string"},
      "old_string": {"type": "string", "description": "Exact text to find"},
      "new_string": {"type": "string", "description": "Replacement text"}
    },
    "required": ["path", "old_string", "new_string"]
  }
}
```

Fuzzy matching: trim whitespace, ignore leading/trailing blank lines.

### glob

```json
{
  "name": "glob",
  "description": "Find files matching a glob pattern",
  "parameters": {
    "properties": {
      "pattern": {"type": "string"},
      "path": {"type": "string"}
    },
    "required": ["pattern"]
  }
}
```

### grep

```json
{
  "name": "grep",
  "description": "Search file contents with regex",
  "parameters": {
    "properties": {
      "pattern": {"type": "string"},
      "path": {"type": "string"},
      "include": {"type": "string", "description": "File glob filter"}
    },
    "required": ["pattern"]
  }
}
```

Implementation: `rg --json` wrapper for speed.

### preview

```json
{
  "name": "preview",
  "description": "Generate a preview of a file (text, image, pdf, video)",
  "parameters": {
    "properties": {
      "path": {"type": "string"}
    },
    "required": ["path"]
  }
}
```

Returns text description or image data for multimodal input.

### question

```json
{
  "name": "question",
  "description": "Ask the user a question and wait for response",
  "parameters": {
    "properties": {
      "question": {"type": "string"},
      "options": {"type": "array", "items": {"type": "string"}}
    },
    "required": ["question"]
  }
}
```

## Permission Flow

```
Tool.Execute() called
    │
    ├─ Permission == PermNone → execute directly
    ├─ Permission == PermRead → execute directly
    ├─ Permission == PermWrite → show confirm dialog → execute if approved
    ├─ Permission == PermDestructive → show confirm dialog → execute if approved
    └─ Permission == PermExecute → show command + confirm → execute if approved
```
