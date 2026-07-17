// Package protocol defines shared types for the Think-Thumb protocol.
//
// These types are used for agent-tool communication and message passing.
package protocol

// Message represents a protocol message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ToolDef defines an available tool for the agent.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ToolResult is the result of a tool execution.
type ToolResult struct {
	ToolName string `json:"tool_name"`
	Output   string `json:"output"`
	Error    string `json:"error,omitempty"`
}
