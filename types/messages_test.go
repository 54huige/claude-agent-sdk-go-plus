package types

import (
	"testing"
)

func TestMessageInterface(t *testing.T) {
	tests := []struct {
		name     string
		message  Message
		wantType string
	}{
		{
			name:     "UserMessage",
			message:  &UserMessage{Type: "user"},
			wantType: "user",
		},
		{
			name:     "AssistantMessage",
			message:  &AssistantMessage{Type: "assistant"},
			wantType: "assistant",
		},
		{
			name:     "SystemMessage",
			message:  &SystemMessage{Type: "system"},
			wantType: "system",
		},
		{
			name:     "ResultMessage",
			message:  &ResultMessage{Type: "result"},
			wantType: "result",
		},
		{
			name:     "StreamEvent",
			message:  &StreamEvent{Type: "stream_event"},
			wantType: "stream_event",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.message.GetMessageType(); got != tt.wantType {
				t.Errorf("%s.GetMessageType() = %q; want %q", tt.name, got, tt.wantType)
			}
		})
	}
}

func TestUserMessage(t *testing.T) {
	tests := []struct {
		name    string
		msg     *UserMessage
		wantErr bool
	}{
		{
			name: "string content",
			msg: &UserMessage{
				Type:    "user",
				Content: "Hello Claude",
				UUID:    "uuid-123",
			},
			wantErr: false,
		},
		{
			name: "with parent tool use id",
			msg: &UserMessage{
				Type:            "user",
				Content:         "Tool result",
				ParentToolUseID: "tool_123",
			},
			wantErr: false,
		},
		{
			name: "with tool use result",
			msg: &UserMessage{
				Type:          "user",
				Content:       "Result",
				ToolUseResult: map[string]interface{}{"status": "success"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.msg.GetMessageType(); got != "user" {
				t.Errorf("UserMessage.GetMessageType() = %q; want %q", got, "user")
			}
		})
	}
}

func TestAssistantMessage(t *testing.T) {
	tests := []struct {
		name        string
		msg         *AssistantMessage
		wantType    string
		wantModel   string
		wantError   AssistantMessageError
		contentLen  int
	}{
		{
			name: "basic message",
			msg: &AssistantMessage{
				Type:    "assistant",
				Content: []ContentBlock{NewTextBlock("Hello!")},
				Model:   "claude-3-opus",
			},
			wantType:   "assistant",
			wantModel:  "claude-3-opus",
			contentLen: 1,
		},
		{
			name: "with error",
			msg: &AssistantMessage{
				Type:  "assistant",
				Error: AssistantMessageErrorRateLimit,
			},
			wantType:  "assistant",
			wantError: AssistantMessageErrorRateLimit,
		},
		{
			name: "multiple content blocks",
			msg: &AssistantMessage{
				Type: "assistant",
				Content: []ContentBlock{
					NewTextBlock("First"),
					NewThinkingBlock("thinking", "sig"),
					NewToolUseBlock("id", "tool", nil),
				},
				Model: "claude-3-sonnet",
			},
			wantType:   "assistant",
			wantModel:  "claude-3-sonnet",
			contentLen: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.msg.GetMessageType(); got != tt.wantType {
				t.Errorf("AssistantMessage.GetMessageType() = %q; want %q", got, tt.wantType)
			}
			if tt.msg.Model != tt.wantModel {
				t.Errorf("AssistantMessage.Model = %q; want %q", tt.msg.Model, tt.wantModel)
			}
			if tt.msg.Error != tt.wantError {
				t.Errorf("AssistantMessage.Error = %q; want %q", tt.msg.Error, tt.wantError)
			}
			if tt.contentLen > 0 && len(tt.msg.Content) != tt.contentLen {
				t.Errorf("len(AssistantMessage.Content) = %d; want %d", len(tt.msg.Content), tt.contentLen)
			}
		})
	}
}

func TestAssistantMessageErrorConstants(t *testing.T) {
	tests := []struct {
		name  string
		err   AssistantMessageError
		value string
	}{
		{"AuthFailed", AssistantMessageErrorAuthFailed, "authentication_failed"},
		{"Billing", AssistantMessageErrorBilling, "billing_error"},
		{"RateLimit", AssistantMessageErrorRateLimit, "rate_limit"},
		{"InvalidRequest", AssistantMessageErrorInvalidRequest, "invalid_request"},
		{"Server", AssistantMessageErrorServer, "server_error"},
		{"Unknown", AssistantMessageErrorUnknown, "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.err) != tt.value {
				t.Errorf("AssistantMessageError%s = %q; want %q", tt.name, tt.err, tt.value)
			}
		})
	}
}

func TestSystemMessage(t *testing.T) {
	tests := []struct {
		name        string
		msg         *SystemMessage
		wantType    string
		wantSubtype string
	}{
		{
			name: "init subtype",
			msg: &SystemMessage{
				Type:    "system",
				Subtype: "init",
				Data:    map[string]interface{}{"version": "1.0"},
			},
			wantType:    "system",
			wantSubtype: "init",
		},
		{
			name: "status subtype",
			msg: &SystemMessage{
				Type:    "system",
				Subtype: "status",
				Data:    map[string]interface{}{"connected": true},
			},
			wantType:    "system",
			wantSubtype: "status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.msg.GetMessageType(); got != tt.wantType {
				t.Errorf("SystemMessage.GetMessageType() = %q; want %q", got, tt.wantType)
			}
			if tt.msg.Subtype != tt.wantSubtype {
				t.Errorf("SystemMessage.Subtype = %q; want %q", tt.msg.Subtype, tt.wantSubtype)
			}
		})
	}
}

func TestResultMessage(t *testing.T) {
	cost := 0.0025

	tests := []struct {
		name         string
		msg          *ResultMessage
		wantType     string
		wantIsError  bool
		wantNumTurns int
	}{
		{
			name: "success result",
			msg: &ResultMessage{
				Type:         "result",
				Subtype:      "success",
				DurationMs:   1500,
				DurationAPIMs: 1200,
				IsError:      false,
				NumTurns:     3,
				SessionID:    "session_123",
				TotalCostUSD: &cost,
				Result:       "Task completed",
			},
			wantType:     "result",
			wantIsError:  false,
			wantNumTurns: 3,
		},
		{
			name: "error result",
			msg: &ResultMessage{
				Type:       "result",
				IsError:    true,
				ErrorType:  "connection_error",
				ErrorValue: "Failed to connect",
			},
			wantType:    "result",
			wantIsError: true,
		},
		{
			name: "with usage",
			msg: &ResultMessage{
				Type:     "result",
				NumTurns: 5,
				Usage: map[string]interface{}{
					"input_tokens":  1000,
					"output_tokens": 500,
				},
			},
			wantType:     "result",
			wantNumTurns: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.msg.GetMessageType(); got != tt.wantType {
				t.Errorf("ResultMessage.GetMessageType() = %q; want %q", got, tt.wantType)
			}
			if tt.msg.IsError != tt.wantIsError {
				t.Errorf("ResultMessage.IsError = %v; want %v", tt.msg.IsError, tt.wantIsError)
			}
			if tt.wantNumTurns > 0 && tt.msg.NumTurns != tt.wantNumTurns {
				t.Errorf("ResultMessage.NumTurns = %d; want %d", tt.msg.NumTurns, tt.wantNumTurns)
			}
		})
	}
}

func TestStreamEvent(t *testing.T) {
	tests := []struct {
		name      string
		event     *StreamEvent
		wantType  string
		wantUUID  string
	}{
		{
			name: "basic event",
			event: &StreamEvent{
				Type:      "stream_event",
				UUID:      "event_123",
				SessionID: "session_456",
				Event:     map[string]interface{}{"delta": "Hello"},
			},
			wantType: "stream_event",
			wantUUID: "event_123",
		},
		{
			name: "with parent tool use id",
			event: &StreamEvent{
				Type:            "stream_event",
				UUID:            "event_789",
				ParentToolUseID: "tool_abc",
			},
			wantType: "stream_event",
			wantUUID: "event_789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.event.GetMessageType(); got != tt.wantType {
				t.Errorf("StreamEvent.GetMessageType() = %q; want %q", got, tt.wantType)
			}
			if tt.event.UUID != tt.wantUUID {
				t.Errorf("StreamEvent.UUID = %q; want %q", tt.event.UUID, tt.wantUUID)
			}
		})
	}
}
