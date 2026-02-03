package internal

import (
	"testing"

	"claude-agent-sdk-go-plus/types"
)

func TestParseMessage(t *testing.T) {
	tests := []struct {
		name     string
		data     map[string]interface{}
		wantType string
		wantErr  bool
	}{
		{
			name:     "user message",
			data:     map[string]interface{}{"type": "user"},
			wantType: "user",
			wantErr:  false,
		},
		{
			name:     "assistant message",
			data:     map[string]interface{}{"type": "assistant"},
			wantType: "assistant",
			wantErr:  false,
		},
		{
			name:     "system message",
			data:     map[string]interface{}{"type": "system"},
			wantType: "system",
			wantErr:  false,
		},
		{
			name:     "result message",
			data:     map[string]interface{}{"type": "result"},
			wantType: "result",
			wantErr:  false,
		},
		{
			name:     "stream_event message",
			data:     map[string]interface{}{"type": "stream_event"},
			wantType: "stream_event",
			wantErr:  false,
		},
		{
			name:     "unknown type",
			data:     map[string]interface{}{"type": "unknown"},
			wantType: "",
			wantErr:  true,
		},
		{
			name:     "missing type",
			data:     map[string]interface{}{"content": "hello"},
			wantType: "",
			wantErr:  true,
		},
		{
			name:     "nil data",
			data:     nil,
			wantType: "",
			wantErr:  true,
		},
		{
			name:     "empty data",
			data:     map[string]interface{}{},
			wantType: "",
			wantErr:  true,
		},
		{
			name:     "type is not string",
			data:     map[string]interface{}{"type": 123},
			wantType: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := ParseMessage(tt.data)

			if tt.wantErr {
				if err == nil {
					t.Error("ParseMessage() error = nil; want error")
				}
				return
			}

			if err != nil {
				t.Errorf("ParseMessage() error = %v; want nil", err)
				return
			}

			if msg == nil {
				t.Fatal("ParseMessage() returned nil message")
			}

			if got := msg.GetMessageType(); got != tt.wantType {
				t.Errorf("ParseMessage().GetMessageType() = %q; want %q", got, tt.wantType)
			}
		})
	}
}

func TestParseUserMessage(t *testing.T) {
	tests := []struct {
		name            string
		data            map[string]interface{}
		wantUUID        string
		wantParentID    string
		wantContent     interface{}
		wantToolResult  bool
	}{
		{
			name: "basic user message",
			data: map[string]interface{}{
				"type": "user",
				"uuid": "uuid-123",
				"message": map[string]interface{}{
					"content": "Hello Claude",
				},
			},
			wantUUID:    "uuid-123",
			wantContent: "Hello Claude",
		},
		{
			name: "with parent tool use id",
			data: map[string]interface{}{
				"type":               "user",
				"parent_tool_use_id": "tool_456",
			},
			wantParentID: "tool_456",
		},
		{
			name: "with tool use result",
			data: map[string]interface{}{
				"type": "user",
				"tool_use_result": map[string]interface{}{
					"status": "success",
				},
			},
			wantToolResult: true,
		},
		{
			name: "minimal user message",
			data: map[string]interface{}{
				"type": "user",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := ParseMessage(tt.data)
			if err != nil {
				t.Fatalf("ParseMessage() error = %v", err)
			}

			userMsg, ok := msg.(*types.UserMessage)
			if !ok {
				t.Fatal("ParseMessage() did not return *types.UserMessage")
			}

			if userMsg.UUID != tt.wantUUID {
				t.Errorf("UserMessage.UUID = %q; want %q", userMsg.UUID, tt.wantUUID)
			}

			if userMsg.ParentToolUseID != tt.wantParentID {
				t.Errorf("UserMessage.ParentToolUseID = %q; want %q", userMsg.ParentToolUseID, tt.wantParentID)
			}

			if tt.wantToolResult && userMsg.ToolUseResult == nil {
				t.Error("UserMessage.ToolUseResult = nil; want non-nil")
			}
		})
	}
}

func TestParseAssistantMessage(t *testing.T) {
	tests := []struct {
		name         string
		data         map[string]interface{}
		wantModel    string
		wantError    types.AssistantMessageError
		wantParentID string
		contentLen   int
	}{
		{
			name: "basic assistant message",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"model": "claude-3-opus",
					"content": []interface{}{
						map[string]interface{}{"type": "text", "text": "Hello!"},
					},
				},
			},
			wantModel:  "claude-3-opus",
			contentLen: 1,
		},
		{
			name: "with error",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"error": "rate_limit",
				},
			},
			wantError: types.AssistantMessageErrorRateLimit,
		},
		{
			name: "with parent tool use id",
			data: map[string]interface{}{
				"type":               "assistant",
				"parent_tool_use_id": "tool_123",
			},
			wantParentID: "tool_123",
		},
		{
			name: "multiple content blocks",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{"type": "text", "text": "First"},
						map[string]interface{}{"type": "thinking", "thinking": "Hmm...", "signature": "sig"},
						map[string]interface{}{"type": "tool_use", "id": "t1", "name": "read", "input": map[string]interface{}{}},
					},
				},
			},
			contentLen: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := ParseMessage(tt.data)
			if err != nil {
				t.Fatalf("ParseMessage() error = %v", err)
			}

			assistantMsg, ok := msg.(*types.AssistantMessage)
			if !ok {
				t.Fatal("ParseMessage() did not return *types.AssistantMessage")
			}

			if assistantMsg.Model != tt.wantModel {
				t.Errorf("AssistantMessage.Model = %q; want %q", assistantMsg.Model, tt.wantModel)
			}

			if assistantMsg.Error != tt.wantError {
				t.Errorf("AssistantMessage.Error = %q; want %q", assistantMsg.Error, tt.wantError)
			}

			if assistantMsg.ParentToolUseID != tt.wantParentID {
				t.Errorf("AssistantMessage.ParentToolUseID = %q; want %q", assistantMsg.ParentToolUseID, tt.wantParentID)
			}

			if tt.contentLen > 0 && len(assistantMsg.Content) != tt.contentLen {
				t.Errorf("len(AssistantMessage.Content) = %d; want %d", len(assistantMsg.Content), tt.contentLen)
			}
		})
	}
}

func TestParseContentBlocks(t *testing.T) {
	tests := []struct {
		name       string
		data       map[string]interface{}
		wantBlocks []string // expected block types
	}{
		{
			name: "text block",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{"type": "text", "text": "Hello"},
					},
				},
			},
			wantBlocks: []string{"text"},
		},
		{
			name: "thinking block",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{"type": "thinking", "thinking": "Let me think...", "signature": "abc"},
					},
				},
			},
			wantBlocks: []string{"thinking"},
		},
		{
			name: "tool_use block",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{
							"type":  "tool_use",
							"id":    "tool_123",
							"name":  "read_file",
							"input": map[string]interface{}{"path": "/tmp/test.txt"},
						},
					},
				},
			},
			wantBlocks: []string{"tool_use"},
		},
		{
			name: "tool_result block",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{
							"type":        "tool_result",
							"tool_use_id": "tool_123",
							"content":     "File contents",
							"is_error":    false,
						},
					},
				},
			},
			wantBlocks: []string{"tool_result"},
		},
		{
			name: "mixed blocks",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{"type": "text", "text": "I'll read the file"},
						map[string]interface{}{"type": "tool_use", "id": "t1", "name": "read", "input": map[string]interface{}{}},
						map[string]interface{}{"type": "text", "text": "Done!"},
					},
				},
			},
			wantBlocks: []string{"text", "tool_use", "text"},
		},
		{
			name: "unknown block type is skipped",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{"type": "unknown_type"},
						map[string]interface{}{"type": "text", "text": "Valid"},
					},
				},
			},
			wantBlocks: []string{"text"},
		},
		{
			name: "invalid content item is skipped",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						"not a map",
						map[string]interface{}{"type": "text", "text": "Valid"},
					},
				},
			},
			wantBlocks: []string{"text"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := ParseMessage(tt.data)
			if err != nil {
				t.Fatalf("ParseMessage() error = %v", err)
			}

			assistantMsg, ok := msg.(*types.AssistantMessage)
			if !ok {
				t.Fatal("ParseMessage() did not return *types.AssistantMessage")
			}

			if len(assistantMsg.Content) != len(tt.wantBlocks) {
				t.Errorf("len(Content) = %d; want %d", len(assistantMsg.Content), len(tt.wantBlocks))
				return
			}

			for i, block := range assistantMsg.Content {
				if block.GetType() != tt.wantBlocks[i] {
					t.Errorf("Content[%d].GetType() = %q; want %q", i, block.GetType(), tt.wantBlocks[i])
				}
			}
		})
	}
}

func TestParseSystemMessage(t *testing.T) {
	tests := []struct {
		name        string
		data        map[string]interface{}
		wantSubtype string
	}{
		{
			name: "with subtype",
			data: map[string]interface{}{
				"type":    "system",
				"subtype": "init",
			},
			wantSubtype: "init",
		},
		{
			name: "without subtype",
			data: map[string]interface{}{
				"type": "system",
			},
			wantSubtype: "",
		},
		{
			name: "with data",
			data: map[string]interface{}{
				"type":    "system",
				"subtype": "status",
				"version": "1.0.0",
			},
			wantSubtype: "status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := ParseMessage(tt.data)
			if err != nil {
				t.Fatalf("ParseMessage() error = %v", err)
			}

			systemMsg, ok := msg.(*types.SystemMessage)
			if !ok {
				t.Fatal("ParseMessage() did not return *types.SystemMessage")
			}

			if systemMsg.Subtype != tt.wantSubtype {
				t.Errorf("SystemMessage.Subtype = %q; want %q", systemMsg.Subtype, tt.wantSubtype)
			}

			// Data should contain the original data
			if systemMsg.Data == nil {
				t.Error("SystemMessage.Data = nil; want non-nil")
			}
		})
	}
}

func TestParseResultMessage(t *testing.T) {
	tests := []struct {
		name          string
		data          map[string]interface{}
		wantSubtype   string
		wantDuration  int
		wantIsError   bool
		wantNumTurns  int
		wantSessionID string
		wantCost      bool
		wantResult    string
	}{
		{
			name: "full result message",
			data: map[string]interface{}{
				"type":            "result",
				"subtype":         "success",
				"duration_ms":     float64(1500),
				"duration_api_ms": float64(1200),
				"is_error":        false,
				"num_turns":       float64(3),
				"session_id":      "session_123",
				"total_cost_usd":  float64(0.0025),
				"result":          "Task completed",
				"usage": map[string]interface{}{
					"input_tokens":  float64(1000),
					"output_tokens": float64(500),
				},
			},
			wantSubtype:   "success",
			wantDuration:  1500,
			wantIsError:   false,
			wantNumTurns:  3,
			wantSessionID: "session_123",
			wantCost:      true,
			wantResult:    "Task completed",
		},
		{
			name: "error result",
			data: map[string]interface{}{
				"type":     "result",
				"is_error": true,
			},
			wantIsError: true,
		},
		{
			name: "minimal result",
			data: map[string]interface{}{
				"type": "result",
			},
		},
		{
			name: "with structured output",
			data: map[string]interface{}{
				"type": "result",
				"structured_output": map[string]interface{}{
					"answer": 42,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := ParseMessage(tt.data)
			if err != nil {
				t.Fatalf("ParseMessage() error = %v", err)
			}

			resultMsg, ok := msg.(*types.ResultMessage)
			if !ok {
				t.Fatal("ParseMessage() did not return *types.ResultMessage")
			}

			if resultMsg.Subtype != tt.wantSubtype {
				t.Errorf("ResultMessage.Subtype = %q; want %q", resultMsg.Subtype, tt.wantSubtype)
			}

			if resultMsg.DurationMs != tt.wantDuration {
				t.Errorf("ResultMessage.DurationMs = %d; want %d", resultMsg.DurationMs, tt.wantDuration)
			}

			if resultMsg.IsError != tt.wantIsError {
				t.Errorf("ResultMessage.IsError = %v; want %v", resultMsg.IsError, tt.wantIsError)
			}

			if resultMsg.NumTurns != tt.wantNumTurns {
				t.Errorf("ResultMessage.NumTurns = %d; want %d", resultMsg.NumTurns, tt.wantNumTurns)
			}

			if resultMsg.SessionID != tt.wantSessionID {
				t.Errorf("ResultMessage.SessionID = %q; want %q", resultMsg.SessionID, tt.wantSessionID)
			}

			if tt.wantCost && resultMsg.TotalCostUSD == nil {
				t.Error("ResultMessage.TotalCostUSD = nil; want non-nil")
			}

			if resultMsg.Result != tt.wantResult {
				t.Errorf("ResultMessage.Result = %q; want %q", resultMsg.Result, tt.wantResult)
			}
		})
	}
}

func TestParseStreamEvent(t *testing.T) {
	tests := []struct {
		name          string
		data          map[string]interface{}
		wantUUID      string
		wantSessionID string
		wantParentID  string
		wantEvent     bool
	}{
		{
			name: "full stream event",
			data: map[string]interface{}{
				"type":               "stream_event",
				"uuid":               "event_123",
				"session_id":         "session_456",
				"parent_tool_use_id": "tool_789",
				"event": map[string]interface{}{
					"delta": "Hello",
				},
			},
			wantUUID:      "event_123",
			wantSessionID: "session_456",
			wantParentID:  "tool_789",
			wantEvent:     true,
		},
		{
			name: "minimal stream event",
			data: map[string]interface{}{
				"type": "stream_event",
			},
		},
		{
			name: "with event data",
			data: map[string]interface{}{
				"type": "stream_event",
				"event": map[string]interface{}{
					"type":  "content_block_delta",
					"delta": map[string]interface{}{"text": "Hi"},
				},
			},
			wantEvent: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := ParseMessage(tt.data)
			if err != nil {
				t.Fatalf("ParseMessage() error = %v", err)
			}

			streamEvent, ok := msg.(*types.StreamEvent)
			if !ok {
				t.Fatal("ParseMessage() did not return *types.StreamEvent")
			}

			if streamEvent.UUID != tt.wantUUID {
				t.Errorf("StreamEvent.UUID = %q; want %q", streamEvent.UUID, tt.wantUUID)
			}

			if streamEvent.SessionID != tt.wantSessionID {
				t.Errorf("StreamEvent.SessionID = %q; want %q", streamEvent.SessionID, tt.wantSessionID)
			}

			if streamEvent.ParentToolUseID != tt.wantParentID {
				t.Errorf("StreamEvent.ParentToolUseID = %q; want %q", streamEvent.ParentToolUseID, tt.wantParentID)
			}

			if tt.wantEvent && streamEvent.Event == nil {
				t.Error("StreamEvent.Event = nil; want non-nil")
			}
		})
	}
}

func TestParseToolResultBlock_IsError(t *testing.T) {
	tests := []struct {
		name        string
		data        map[string]interface{}
		wantIsError *bool
	}{
		{
			name: "is_error true",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{
							"type":        "tool_result",
							"tool_use_id": "t1",
							"is_error":    true,
						},
					},
				},
			},
			wantIsError: boolPtr(true),
		},
		{
			name: "is_error false",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{
							"type":        "tool_result",
							"tool_use_id": "t1",
							"is_error":    false,
						},
					},
				},
			},
			wantIsError: boolPtr(false),
		},
		{
			name: "is_error not set",
			data: map[string]interface{}{
				"type": "assistant",
				"message": map[string]interface{}{
					"content": []interface{}{
						map[string]interface{}{
							"type":        "tool_result",
							"tool_use_id": "t1",
						},
					},
				},
			},
			wantIsError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := ParseMessage(tt.data)
			if err != nil {
				t.Fatalf("ParseMessage() error = %v", err)
			}

			assistantMsg := msg.(*types.AssistantMessage)
			if len(assistantMsg.Content) == 0 {
				t.Fatal("No content blocks")
			}

			toolResult, ok := assistantMsg.Content[0].(*types.ToolResultBlock)
			if !ok {
				t.Fatal("First block is not ToolResultBlock")
			}

			if tt.wantIsError == nil {
				if toolResult.IsError != nil {
					t.Errorf("ToolResultBlock.IsError = %v; want nil", *toolResult.IsError)
				}
			} else {
				if toolResult.IsError == nil {
					t.Errorf("ToolResultBlock.IsError = nil; want %v", *tt.wantIsError)
				} else if *toolResult.IsError != *tt.wantIsError {
					t.Errorf("ToolResultBlock.IsError = %v; want %v", *toolResult.IsError, *tt.wantIsError)
				}
			}
		})
	}
}

func boolPtr(b bool) *bool {
	return &b
}
