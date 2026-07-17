package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/friesipayung/think-thumb/internal/agent/tools"
	"github.com/friesipayung/think-thumb/internal/hw"
	"github.com/friesipayung/think-thumb/internal/ollama"
)

func TestRunnerChat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		json.NewEncoder(w).Encode(map[string]any{
			"model": "test",
			"message": map[string]any{
				"role":    "assistant",
				"content": "Hello! How can I help?",
			},
			"done": true,
		})
		w.Write([]byte("\n"))
	}))
	defer srv.Close()

	client := ollama.NewClientWithURL(srv.URL)
	spec := &hw.Spec{CPU: hw.CPUSpec{Model: "Test"}, RAM: hw.RAMSpec{TotalGB: 8}}
	runner := NewRunner(client, tools.DefaultRegistry(), spec, "test")

	ch, err := runner.Chat(context.Background(), "hi")
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	var events []AgentEvent
	for evt := range ch {
		events = append(events, evt)
	}

	if len(events) == 0 {
		t.Fatal("expected at least 1 event")
	}

	last := events[len(events)-1]
	if !last.Done {
		t.Error("last event should be Done=true")
	}
}

func TestRunnerWithToolCall(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		callCount++

		if callCount == 1 {
			// First call: return tool call
			json.NewEncoder(w).Encode(map[string]any{
				"model": "test",
				"message": map[string]any{
					"role":    "assistant",
					"content": "",
					"tool_calls": []map[string]any{
						{
							"function": map[string]any{
								"name":      "bash",
								"arguments": map[string]any{"command": "echo tool_ran"},
							},
						},
					},
				},
				"done": true,
			})
		} else {
			// Second call: final response after tool result
			json.NewEncoder(w).Encode(map[string]any{
				"model": "test",
				"message": map[string]any{
					"role":    "assistant",
					"content": "The command output was: tool_ran",
				},
				"done": true,
			})
		}
		w.Write([]byte("\n"))
	}))
	defer srv.Close()

	client := ollama.NewClientWithURL(srv.URL)
	spec := &hw.Spec{CPU: hw.CPUSpec{Model: "Test"}, RAM: hw.RAMSpec{TotalGB: 8}}
	runner := NewRunner(client, tools.DefaultRegistry(), spec, "test")

	ch, err := runner.Chat(context.Background(), "run echo tool_ran")
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	var events []AgentEvent
	for evt := range ch {
		events = append(events, evt)
	}

	if len(events) < 3 {
		t.Fatalf("expected >= 3 events (tool_start + tool_result + done), got %d", len(events))
	}

	// Check tool call events
	hasToolStart := false
	hasToolResult := false
	for _, evt := range events {
		if evt.Type == EventToolCallStart {
			hasToolStart = true
		}
		if evt.Type == EventToolCallResult {
			hasToolResult = true
		}
	}

	if !hasToolStart {
		t.Error("missing EventToolCallStart")
	}
	if !hasToolResult {
		t.Error("missing EventToolCallResult")
	}
}

func TestBuildSystemPrompt(t *testing.T) {
	spec := &hw.Spec{
		CPU: hw.CPUSpec{Model: "Intel i7"},
		RAM: hw.RAMSpec{TotalGB: 16},
		GPU: []hw.GPUSpec{{Model: "GTX 1060"}},
	}

	client := ollama.NewClient("localhost:11434")
	runner := NewRunner(client, tools.DefaultRegistry(), spec, "gemma4:e2b")

	prompt := runner.BuildSystemPrompt()

	if prompt == "" {
		t.Fatal("system prompt is empty")
	}
	if !contains(prompt, "Intel i7") {
		t.Error("prompt should contain CPU model")
	}
	if !contains(prompt, "16.0GB RAM") {
		t.Error("prompt should contain RAM")
	}
	if !contains(prompt, "GTX 1060") {
		t.Error("prompt should contain GPU model")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
