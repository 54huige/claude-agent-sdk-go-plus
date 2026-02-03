package types

// ContentBlock is an interface for all content block types.
type ContentBlock interface {
	GetType() string
}

// GetType returns the type of TextBlock.
func (b *TextBlock) GetType() string { return b.Type }

// GetType returns the type of ThinkingBlock.
func (b *ThinkingBlock) GetType() string { return b.Type }

// GetType returns the type of ToolUseBlock.
func (b *ToolUseBlock) GetType() string { return b.Type }

// GetType returns the type of ToolResultBlock.
func (b *ToolResultBlock) GetType() string { return b.Type }

// AssistantMessageError defines error types for assistant messages.
type AssistantMessageError string

const (
	AssistantMessageErrorAuthFailed     AssistantMessageError = "authentication_failed"
	AssistantMessageErrorBilling        AssistantMessageError = "billing_error"
	AssistantMessageErrorRateLimit      AssistantMessageError = "rate_limit"
	AssistantMessageErrorInvalidRequest AssistantMessageError = "invalid_request"
	AssistantMessageErrorServer         AssistantMessageError = "server_error"
	AssistantMessageErrorUnknown        AssistantMessageError = "unknown"
)

// UserMessage represents a user message.
type UserMessage struct {
	Type            string                 `json:"type"` // Always "user"
	Content         interface{}            `json:"content"` // string or []ContentBlock
	UUID            string                 `json:"uuid,omitempty"`
	ParentToolUseID string                 `json:"parent_tool_use_id,omitempty"`
	ToolUseResult   map[string]interface{} `json:"tool_use_result,omitempty"`
}

// AssistantMessage represents an assistant message with content blocks.
type AssistantMessage struct {
	Type            string                `json:"type"` // Always "assistant"
	Content         []ContentBlock        `json:"content"`
	Model           string                `json:"model"`
	ParentToolUseID string                `json:"parent_tool_use_id,omitempty"`
	Error           AssistantMessageError `json:"error,omitempty"`
}

// SystemMessage represents a system message with metadata.
type SystemMessage struct {
	Type    string                 `json:"type"` // Always "system"
	Subtype string                 `json:"subtype"`
	Data    map[string]interface{} `json:"data"`
}

// ResultMessage represents a result message with cost and usage information.
type ResultMessage struct {
	Type             string                 `json:"type"` // Always "result"
	Subtype          string                 `json:"subtype"`
	DurationMs       int                    `json:"duration_ms"`
	DurationAPIMs    int                    `json:"duration_api_ms"`
	IsError          bool                   `json:"is_error"`
	ErrorType        string                 `json:"error_type,omitempty"`
	ErrorValue       string                 `json:"error_value,omitempty"`
	NumTurns         int                    `json:"num_turns"`
	SessionID        string                 `json:"session_id"`
	TotalCostUSD     *float64               `json:"total_cost_usd,omitempty"`
	Usage            map[string]interface{} `json:"usage,omitempty"`
	Result           string                 `json:"result,omitempty"`
	StructuredOutput interface{}            `json:"structured_output,omitempty"`
}

// StreamEvent represents a stream event for partial message updates.
type StreamEvent struct {
	Type            string                 `json:"type"` // Always "stream_event"
	UUID            string                 `json:"uuid"`
	SessionID       string                 `json:"session_id"`
	Event           map[string]interface{} `json:"event"`
	ParentToolUseID string                 `json:"parent_tool_use_id,omitempty"`
}

// Message is an interface for all message types.
type Message interface {
	GetMessageType() string
}

// GetMessageType returns the message type.
func (m *UserMessage) GetMessageType() string { return m.Type }

// GetMessageType returns the message type.
func (m *AssistantMessage) GetMessageType() string { return m.Type }

// GetMessageType returns the message type.
func (m *SystemMessage) GetMessageType() string { return m.Type }

// GetMessageType returns the message type.
func (m *ResultMessage) GetMessageType() string { return m.Type }

// GetMessageType returns the message type.
func (m *StreamEvent) GetMessageType() string { return m.Type }
