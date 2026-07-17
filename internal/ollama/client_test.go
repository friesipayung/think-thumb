package ollama

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestChat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var req ChatRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Model != "gemma4:e2b" {
			t.Errorf("model = %q, want %q", req.Model, "gemma4:e2b")
		}

		json.NewEncoder(w).Encode(ChatResponse{
			Model: "gemma4:e2b",
			Message: Message{
				Role:    "assistant",
				Content: "Hello!",
			},
			Done: true,
		})
	}))
	defer srv.Close()

	client := NewClientWithURL(srv.URL)
	resp, err := client.Chat(context.Background(), ChatRequest{
		Model:    "gemma4:e2b",
		Messages: []Message{{Role: "user", Content: "Hi"}},
	})
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}
	if resp.Message.Content != "Hello!" {
		t.Errorf("Content = %q, want %q", resp.Message.Content, "Hello!")
	}
	if !resp.Done {
		t.Error("Done should be true")
	}
}

func TestGenerate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(GenerateResponse{
			Model:    "gemma4:e2b",
			Response: "Generated text",
			Done:     true,
		})
	}))
	defer srv.Close()

	client := NewClientWithURL(srv.URL)
	resp, err := client.Generate(context.Background(), GenerateRequest{
		Model:  "gemma4:e2b",
		Prompt: "Tell me something",
	})
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if resp.Response != "Generated text" {
		t.Errorf("Response = %q, want %q", resp.Response, "Generated text")
	}
}

func TestListModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		json.NewEncoder(w).Encode(TagsResponse{
			Models: []Model{
				{Name: "gemma4:e2b", Size: 1400000000},
				{Name: "llama3.2:1b", Size: 1300000000},
			},
		})
	}))
	defer srv.Close()

	client := NewClientWithURL(srv.URL)
	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels() error: %v", err)
	}
	if len(models) != 2 {
		t.Errorf("len = %d, want 2", len(models))
	}
	if models[0].Name != "gemma4:e2b" {
		t.Errorf("first model = %q, want %q", models[0].Name, "gemma4:e2b")
	}
}

func TestChatStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		flusher, _ := w.(http.Flusher)

		events := []ChatResponse{
			{Model: "gemma4:e2b", Message: Message{Role: "assistant", Content: "Hel"}, Done: false},
			{Model: "gemma4:e2b", Message: Message{Role: "assistant", Content: "lo"}, Done: false},
			{Model: "gemma4:e2b", Message: Message{Role: "assistant", Content: ""}, Done: true},
		}
		for _, evt := range events {
			data, _ := json.Marshal(evt)
			w.Write(data)
			w.Write([]byte("\n"))
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer srv.Close()

	client := NewClientWithURL(srv.URL)
	ch, err := client.ChatStream(context.Background(), ChatRequest{
		Model:    "gemma4:e2b",
		Messages: []Message{{Role: "user", Content: "Hi"}},
	})
	if err != nil {
		t.Fatalf("ChatStream() error: %v", err)
	}

	var events []StreamEvent
	for evt := range ch {
		events = append(events, evt)
	}

	if len(events) != 3 {
		t.Errorf("got %d events, want 3", len(events))
	}
	if !events[len(events)-1].Done {
		t.Error("last event should be Done=true")
	}
}

func TestChatAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"model not found"}`))
	}))
	defer srv.Close()

	client := NewClientWithURL(srv.URL)
	_, err := client.Chat(context.Background(), ChatRequest{
		Model: "nonexistent",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	ollamaErr, ok := err.(*OllamaError)
	if !ok {
		t.Fatalf("expected *OllamaError, got %T", err)
	}
	if ollamaErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", ollamaErr.StatusCode)
	}
}

func TestIsHealthy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Ollama is running"))
	}))
	defer srv.Close()

	client := NewClientWithURL(srv.URL)
	if !client.IsHealthy(context.Background()) {
		t.Error("IsHealthy() should return true")
	}
}

func TestIsHealthyUnreachable(t *testing.T) {
	client := NewClientWithURL("http://127.0.0.1:19999")
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if client.IsHealthy(ctx) {
		t.Error("IsHealthy() should return false for unreachable server")
	}
}

func TestPullModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		events := []PullProgress{
			{Status: "downloading", Total: 100, Completed: 50},
			{Status: "success", Total: 100, Completed: 100},
		}
		for _, evt := range events {
			data, _ := json.Marshal(evt)
			w.Write(data)
			w.Write([]byte("\n"))
		}
	}))
	defer srv.Close()

	client := NewClientWithURL(srv.URL)
	var progress []PullProgress
	err := client.PullModel(context.Background(), "gemma4:e2b", func(p PullProgress) {
		progress = append(progress, p)
	})
	if err != nil {
		t.Fatalf("PullModel() error: %v", err)
	}
	if len(progress) != 2 {
		t.Errorf("got %d progress events, want 2", len(progress))
	}
	if progress[1].Status != "success" {
		t.Errorf("last status = %q, want %q", progress[1].Status, "success")
	}
}

func TestParseThinking(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantThinks string
		wantContent string
	}{
		{
			name:        "no markers",
			input:       "Simple answer",
			wantThinks:  "",
			wantContent: "Simple answer",
		},
		{
			name:        "with thinking",
			input:       "<|channel|>analysis<|message|>Let me think...<|end|><|start|>assistant<|channel|>final<|message|>The answer is 42.",
			wantThinks:  "Let me think...",
			wantContent: "The answer is 42.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			thinks, content := parseThinking(tt.input)
			if thinks != tt.wantThinks {
				t.Errorf("thinking = %q, want %q", thinks, tt.wantThinks)
			}
			if content != tt.wantContent {
				t.Errorf("content = %q, want %q", content, tt.wantContent)
			}
		})
	}
}

func TestNewClient(t *testing.T) {
	c := NewClient("localhost:11434")
	if c.BaseURL != "http://localhost:11434" {
		t.Errorf("BaseURL = %q, want %q", c.BaseURL, "http://localhost:11434")
	}
}
