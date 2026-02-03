package types

import (
	"testing"
)

func TestNewTextBlock(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		wantType string
		wantText string
	}{
		{"simple text", "Hello World", "text", "Hello World"},
		{"empty text", "", "text", ""},
		{"unicode text", "你好世界 🌍", "text", "你好世界 🌍"},
		{"multiline text", "line1\nline2\nline3", "text", "line1\nline2\nline3"},
		{"special chars", "<script>alert('xss')</script>", "text", "<script>alert('xss')</script>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewTextBlock(tt.text)
			if got == nil {
				t.Fatal("NewTextBlock() returned nil")
			}
			if got.Type != tt.wantType {
				t.Errorf("NewTextBlock().Type = %q; want %q", got.Type, tt.wantType)
			}
			if got.Text != tt.wantText {
				t.Errorf("NewTextBlock().Text = %q; want %q", got.Text, tt.wantText)
			}
		})
	}
}

func TestTextBlock_GetType(t *testing.T) {
	block := NewTextBlock("test")
	if got := block.GetType(); got != "text" {
		t.Errorf("TextBlock.GetType() = %q; want %q", got, "text")
	}
}

func TestNewThinkingBlock(t *testing.T) {
	tests := []struct {
		name          string
		thinking      string
		signature     string
		wantType      string
		wantThinking  string
		wantSignature string
	}{
		{"basic thinking", "I am thinking...", "sig123", "thinking", "I am thinking...", "sig123"},
		{"empty values", "", "", "thinking", "", ""},
		{"long thinking", "This is a very long thinking process that spans multiple sentences.", "abc", "thinking", "This is a very long thinking process that spans multiple sentences.", "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewThinkingBlock(tt.thinking, tt.signature)
			if got == nil {
				t.Fatal("NewThinkingBlock() returned nil")
			}
			if got.Type != tt.wantType {
				t.Errorf("NewThinkingBlock().Type = %q; want %q", got.Type, tt.wantType)
			}
			if got.Thinking != tt.wantThinking {
				t.Errorf("NewThinkingBlock().Thinking = %q; want %q", got.Thinking, tt.wantThinking)
			}
			if got.Signature != tt.wantSignature {
				t.Errorf("NewThinkingBlock().Signature = %q; want %q", got.Signature, tt.wantSignature)
			}
		})
	}
}

func TestThinkingBlock_GetType(t *testing.T) {
	block := NewThinkingBlock("thinking", "sig")
	if got := block.GetType(); got != "thinking" {
		t.Errorf("ThinkingBlock.GetType() = %q; want %q", got, "thinking")
	}
}

func TestNewToolUseBlock(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		toolName  string
		input     map[string]interface{}
		wantType  string
		wantID    string
		wantName  string
		wantInput map[string]interface{}
	}{
		{
			name:      "basic tool use",
			id:        "tool_123",
			toolName:  "read_file",
			input:     map[string]interface{}{"path": "/tmp/test.txt"},
			wantType:  "tool_use",
			wantID:    "tool_123",
			wantName:  "read_file",
			wantInput: map[string]interface{}{"path": "/tmp/test.txt"},
		},
		{
			name:      "empty input",
			id:        "tool_456",
			toolName:  "list_files",
			input:     map[string]interface{}{},
			wantType:  "tool_use",
			wantID:    "tool_456",
			wantName:  "list_files",
			wantInput: map[string]interface{}{},
		},
		{
			name:      "nil input",
			id:        "tool_789",
			toolName:  "get_status",
			input:     nil,
			wantType:  "tool_use",
			wantID:    "tool_789",
			wantName:  "get_status",
			wantInput: nil,
		},
		{
			name:     "complex input",
			id:       "tool_abc",
			toolName: "execute",
			input: map[string]interface{}{
				"command": "ls",
				"args":    []string{"-la", "/tmp"},
				"timeout": 30,
			},
			wantType: "tool_use",
			wantID:   "tool_abc",
			wantName: "execute",
			wantInput: map[string]interface{}{
				"command": "ls",
				"args":    []string{"-la", "/tmp"},
				"timeout": 30,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewToolUseBlock(tt.id, tt.toolName, tt.input)
			if got == nil {
				t.Fatal("NewToolUseBlock() returned nil")
			}
			if got.Type != tt.wantType {
				t.Errorf("NewToolUseBlock().Type = %q; want %q", got.Type, tt.wantType)
			}
			if got.ID != tt.wantID {
				t.Errorf("NewToolUseBlock().ID = %q; want %q", got.ID, tt.wantID)
			}
			if got.Name != tt.wantName {
				t.Errorf("NewToolUseBlock().Name = %q; want %q", got.Name, tt.wantName)
			}
		})
	}
}

func TestToolUseBlock_GetType(t *testing.T) {
	block := NewToolUseBlock("id", "name", nil)
	if got := block.GetType(); got != "tool_use" {
		t.Errorf("ToolUseBlock.GetType() = %q; want %q", got, "tool_use")
	}
}

func TestNewToolResultBlock(t *testing.T) {
	boolTrue := true
	boolFalse := false

	tests := []struct {
		name          string
		toolUseID     string
		content       interface{}
		isError       *bool
		wantType      string
		wantToolUseID string
		wantIsError   *bool
	}{
		{
			name:          "success result",
			toolUseID:     "tool_123",
			content:       "File contents here",
			isError:       &boolFalse,
			wantType:      "tool_result",
			wantToolUseID: "tool_123",
			wantIsError:   &boolFalse,
		},
		{
			name:          "error result",
			toolUseID:     "tool_456",
			content:       "Error: file not found",
			isError:       &boolTrue,
			wantType:      "tool_result",
			wantToolUseID: "tool_456",
			wantIsError:   &boolTrue,
		},
		{
			name:          "nil isError",
			toolUseID:     "tool_789",
			content:       "Some content",
			isError:       nil,
			wantType:      "tool_result",
			wantToolUseID: "tool_789",
			wantIsError:   nil,
		},
		{
			name:          "complex content",
			toolUseID:     "tool_abc",
			content:       map[string]interface{}{"status": "ok", "data": []int{1, 2, 3}},
			isError:       &boolFalse,
			wantType:      "tool_result",
			wantToolUseID: "tool_abc",
			wantIsError:   &boolFalse,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewToolResultBlock(tt.toolUseID, tt.content, tt.isError)
			if got == nil {
				t.Fatal("NewToolResultBlock() returned nil")
			}
			if got.Type != tt.wantType {
				t.Errorf("NewToolResultBlock().Type = %q; want %q", got.Type, tt.wantType)
			}
			if got.ToolUseID != tt.wantToolUseID {
				t.Errorf("NewToolResultBlock().ToolUseID = %q; want %q", got.ToolUseID, tt.wantToolUseID)
			}
			if tt.wantIsError == nil {
				if got.IsError != nil {
					t.Errorf("NewToolResultBlock().IsError = %v; want nil", *got.IsError)
				}
			} else {
				if got.IsError == nil {
					t.Errorf("NewToolResultBlock().IsError = nil; want %v", *tt.wantIsError)
				} else if *got.IsError != *tt.wantIsError {
					t.Errorf("NewToolResultBlock().IsError = %v; want %v", *got.IsError, *tt.wantIsError)
				}
			}
		})
	}
}

func TestToolResultBlock_GetType(t *testing.T) {
	block := NewToolResultBlock("id", "content", nil)
	if got := block.GetType(); got != "tool_result" {
		t.Errorf("ToolResultBlock.GetType() = %q; want %q", got, "tool_result")
	}
}

// Test ContentBlock interface implementation
func TestContentBlockInterface(t *testing.T) {
	tests := []struct {
		name     string
		block    ContentBlock
		wantType string
	}{
		{"TextBlock", NewTextBlock("test"), "text"},
		{"ThinkingBlock", NewThinkingBlock("thinking", "sig"), "thinking"},
		{"ToolUseBlock", NewToolUseBlock("id", "name", nil), "tool_use"},
		{"ToolResultBlock", NewToolResultBlock("id", "content", nil), "tool_result"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.block.GetType(); got != tt.wantType {
				t.Errorf("%s.GetType() = %q; want %q", tt.name, got, tt.wantType)
			}
		})
	}
}
