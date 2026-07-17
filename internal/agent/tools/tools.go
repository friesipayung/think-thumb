package tools

import (
	"context"
	"fmt"

	"github.com/friesipayung/think-thumb/internal/ollama"
)

// PermissionLevel defines tool permission requirements.
type PermissionLevel int

const (
	PermNone       PermissionLevel = iota // safe, no confirmation
	PermRead                              // read-only access
	PermWrite                             // write access, confirm once
	PermDestructive                       // delete/move, confirm each
	PermExecute                           // shell execution, confirm each
)

// ExecContext provides context for tool execution.
type ExecContext struct {
	SessionID string
	CWD       string
	WorkDir   string
	User      string
}

// Result is the output of a tool execution.
type Result struct {
	Content  string
	IsError  bool
	Metadata map[string]any
}

// ExecuteFunc is the function signature for tool execution.
type ExecuteFunc func(ctx context.Context, input map[string]any, execCtx ExecContext) (Result, error)

// Tool is a capability the agent can invoke.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Execute     ExecuteFunc
	Permission  PermissionLevel
}

// Registry holds available tools.
type Registry struct {
	tools map[string]Tool
}

// NewRegistry creates an empty tool registry.
func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

// Register adds a tool to the registry.
func (r *Registry) Register(t Tool) {
	r.tools[t.Name] = t
}

// Get returns a tool by name.
func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// List returns all registered tools.
func (r *Registry) List() []Tool {
	result := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		result = append(result, t)
	}
	return result
}

// Execute runs a tool by name.
func (r *Registry) Execute(ctx context.Context, name string, input map[string]any, execCtx ExecContext) (Result, error) {
	t, ok := r.tools[name]
	if !ok {
		return Result{Content: fmt.Sprintf("tool %q not found", name), IsError: true}, nil
	}
	return t.Execute(ctx, input, execCtx)
}

// Materialize converts registered tools to Ollama ToolDefs for the LLM.
func (r *Registry) Materialize() []ollama.ToolDef {
	defs := make([]ollama.ToolDef, 0, len(r.tools))
	for _, t := range r.tools {
		defs = append(defs, ollama.ToolDef{
			Type: "function",
			Function: ollama.ToolFunction{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.InputSchema,
			},
		})
	}
	return defs
}

// DefaultRegistry creates a registry with all built-in tools.
func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(BashTool)
	r.Register(ReadTool)
	r.Register(WriteTool)
	r.Register(EditTool)
	r.Register(GlobTool)
	r.Register(GrepTool)
	return r
}
