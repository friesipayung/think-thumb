package agent

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/friesipayung/think-thumb/internal/agent/tools"
	"github.com/friesipayung/think-thumb/internal/hw"
	"github.com/friesipayung/think-thumb/internal/ollama"
)

// AgentEventType identifies the type of agent event.
type AgentEventType int

const (
	EventTextDelta AgentEventType = iota
	EventThinkingDelta
	EventToolCallStart
	EventToolCallResult
	EventDone
	EventError
)

// AgentEvent is emitted by the Runner during execution.
type AgentEvent struct {
	Type     AgentEventType
	Content  string
	ToolName string
	ToolResult *tools.Result
	Error    error
	Done     bool
}

// Runner executes the agent loop: user input → LLM → tool calls → LLM → response.
type Runner struct {
	ollama  *ollama.Client
	tools   *tools.Registry
	spec    *hw.Spec
	model   string
	system  string
	cwd     string
	eventCh chan AgentEvent
}

// NewRunner creates a new agent runner.
func NewRunner(client *ollama.Client, registry *tools.Registry, spec *hw.Spec, model string) *Runner {
	cwd, _ := os.Getwd()
	return &Runner{
		ollama: client,
		tools:  registry,
		spec:   spec,
		model:  model,
		cwd:    cwd,
	}
}

// SetCWD sets the working directory for tool execution.
func (r *Runner) SetCWD(cwd string) {
	r.cwd = cwd
}

// Run processes a user message and returns a channel of events.
func (r *Runner) Run(ctx context.Context, messages []ollama.Message) (<-chan AgentEvent, error) {
	r.eventCh = make(chan AgentEvent, 64)

	go func() {
		defer close(r.eventCh)
		r.runLoop(ctx, messages)
	}()

	return r.eventCh, nil
}

// runLoop is the core agent loop: send to LLM, handle tool calls, repeat.
func (r *Runner) runLoop(ctx context.Context, messages []ollama.Message) {
	const maxIterations = 10

	for iteration := 0; iteration < maxIterations; iteration++ {
		// Build request
		req := ollama.ChatRequest{
			Model:    r.model,
			Messages: messages,
			Tools:    r.tools.Materialize(),
		}

		// Stream response
		ch, err := r.ollama.ChatStream(ctx, req)
		if err != nil {
			r.emit(AgentEvent{Type: EventError, Error: err})
			return
		}

		var fullContent string
		var toolCalls []ollama.ToolCall

		for evt := range ch {
			if evt.Thinking != "" {
				r.emit(AgentEvent{Type: EventThinkingDelta, Content: evt.Thinking})
			}
			if evt.Content != "" {
				r.emit(AgentEvent{Type: EventTextDelta, Content: evt.Content})
				fullContent += evt.Content
			}
			if len(evt.ToolCalls) > 0 {
				toolCalls = append(toolCalls, evt.ToolCalls...)
			}

			if evt.Done {
				break
			}
		}

		// If no tool calls, we're done
		if len(toolCalls) == 0 {
			messages = append(messages, ollama.Message{
				Role:    "assistant",
				Content: fullContent,
			})
			r.emit(AgentEvent{Type: EventDone, Done: true})
			return
		}

		// Execute tool calls
		assistantMsg := ollama.Message{
			Role:      "assistant",
			Content:   fullContent,
			ToolCalls: toolCalls,
		}
		messages = append(messages, assistantMsg)

		for _, tc := range toolCalls {
			r.emit(AgentEvent{
				Type:     EventToolCallStart,
				ToolName: tc.Function.Name,
			})

			execCtx := tools.ExecContext{
				CWD: r.cwd,
			}

			result, err := r.tools.Execute(ctx, tc.Function.Name, tc.Function.Arguments, execCtx)
			if err != nil {
				result = tools.Result{Content: fmt.Sprintf("tool error: %v", err), IsError: true}
			}

			r.emit(AgentEvent{
				Type:       EventToolCallResult,
				ToolName:   tc.Function.Name,
				ToolResult: &result,
			})

			// Add tool result to messages
			messages = append(messages, ollama.Message{
				Role:       "tool",
				Content:    result.Content,
				ToolCallID: tc.Function.Name,
			})
		}
		// Loop back to send tool results to LLM
	}

	r.emit(AgentEvent{Type: EventError, Error: fmt.Errorf("max iterations (%d) reached", maxIterations)})
}

func (r *Runner) emit(evt AgentEvent) {
	select {
	case r.eventCh <- evt:
	default:
		// Channel full, drop event (non-blocking)
	}
}

// BuildSystemPrompt generates the system prompt with hardware context.
func (r *Runner) BuildSystemPrompt() string {
	gpuName := "none"
	if len(r.spec.GPU) > 0 {
		gpuName = r.spec.GPU[0].Model
	}

	return fmt.Sprintf(`You are Think-Thumb, an AI assistant running on a bootable USB drive.
Current directory: %s
Date: %s
Hardware: %s / %.1fGB RAM / %s
Model: %s

You have access to tools. Use them to help the user.
When editing files, always show the diff before applying.
When running commands, explain what you're doing.`,
		r.cwd,
		time.Now().Format("2006-01-02"),
		r.spec.CPU.Model,
		r.spec.RAM.TotalGB,
		gpuName,
		r.model,
	)
}

// Chat is a convenience method for single-message interaction.
func (r *Runner) Chat(ctx context.Context, userMsg string) (<-chan AgentEvent, error) {
	systemPrompt := r.BuildSystemPrompt()
	messages := []ollama.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userMsg},
	}
	return r.Run(ctx, messages)
}
