package types

// TextBlock represents a text content block.
type TextBlock struct {
	Type string `json:"type"` // Always "text"
	Text string `json:"text"`
}

// NewTextBlock creates a new TextBlock.
func NewTextBlock(text string) *TextBlock {
	return &TextBlock{Type: "text", Text: text}
}

// ThinkingBlock represents a thinking content block.
type ThinkingBlock struct {
	Type      string `json:"type"` // Always "thinking"
	Thinking  string `json:"thinking"`
	Signature string `json:"signature"`
}

// NewThinkingBlock creates a new ThinkingBlock.
func NewThinkingBlock(thinking, signature string) *ThinkingBlock {
	return &ThinkingBlock{Type: "thinking", Thinking: thinking, Signature: signature}
}

// ToolUseBlock represents a tool use content block.
type ToolUseBlock struct {
	Type  string                 `json:"type"` // Always "tool_use"
	ID    string                 `json:"id"`
	Name  string                 `json:"name"`
	Input map[string]interface{} `json:"input"`
}

// NewToolUseBlock creates a new ToolUseBlock.
func NewToolUseBlock(id, name string, input map[string]interface{}) *ToolUseBlock {
	return &ToolUseBlock{Type: "tool_use", ID: id, Name: name, Input: input}
}

// ToolResultBlock represents a tool result content block.
type ToolResultBlock struct {
	Type      string      `json:"type"` // Always "tool_result"
	ToolUseID string      `json:"tool_use_id"`
	Content   interface{} `json:"content,omitempty"` // string or []map[string]interface{}
	IsError   *bool       `json:"is_error,omitempty"`
}

// NewToolResultBlock creates a new ToolResultBlock.
func NewToolResultBlock(toolUseID string, content interface{}, isError *bool) *ToolResultBlock {
	return &ToolResultBlock{
		Type:      "tool_result",
		ToolUseID: toolUseID,
		Content:   content,
		IsError:   isError,
	}
}
