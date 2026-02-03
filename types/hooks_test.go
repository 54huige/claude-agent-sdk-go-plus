package types

import (
	"context"
	"testing"
)

// TestHookEvent tests HookEvent type and constants
func TestHookEvent(t *testing.T) {
	tests := []struct {
		name     string
		event    HookEvent
		expected string
	}{
		{"PreToolUse", HookEventPreToolUse, "PreToolUse"},
		{"PostToolUse", HookEventPostToolUse, "PostToolUse"},
		{"PostToolUseFailure", HookEventPostToolUseFailure, "PostToolUseFailure"},
		{"UserPromptSubmit", HookEventUserPromptSubmit, "UserPromptSubmit"},
		{"Stop", HookEventStop, "Stop"},
		{"SubagentStop", HookEventSubagentStop, "SubagentStop"},
		{"PreCompact", HookEventPreCompact, "PreCompact"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.event) != tt.expected {
				t.Errorf("HookEvent %s = %s, want %s", tt.name, tt.event, tt.expected)
			}
		})
	}
}

// TestBaseHookInput tests BaseHookInput struct
func TestBaseHookInput(t *testing.T) {
	input := BaseHookInput{
		SessionID:      "session-123",
		TranscriptPath: "/path/to/transcript",
		Cwd:            "/working/dir",
		PermissionMode: "default",
	}

	if input.SessionID != "session-123" {
		t.Errorf("SessionID = %s, want session-123", input.SessionID)
	}
	if input.TranscriptPath != "/path/to/transcript" {
		t.Errorf("TranscriptPath = %s, want /path/to/transcript", input.TranscriptPath)
	}
	if input.Cwd != "/working/dir" {
		t.Errorf("Cwd = %s, want /working/dir", input.Cwd)
	}
	if input.PermissionMode != "default" {
		t.Errorf("PermissionMode = %s, want default", input.PermissionMode)
	}
}

// TestPreToolUseHookInput tests PreToolUseHookInput struct
func TestPreToolUseHookInput(t *testing.T) {
	input := PreToolUseHookInput{
		BaseHookInput: BaseHookInput{
			SessionID:      "session-123",
			TranscriptPath: "/path/to/transcript",
			Cwd:            "/working/dir",
		},
		HookEventName: HookEventPreToolUse,
		ToolName:      "Bash",
		ToolInput:     map[string]interface{}{"command": "ls -la"},
	}

	if input.HookEventName != HookEventPreToolUse {
		t.Errorf("HookEventName = %s, want PreToolUse", input.HookEventName)
	}
	if input.ToolName != "Bash" {
		t.Errorf("ToolName = %s, want Bash", input.ToolName)
	}
	if input.ToolInput["command"] != "ls -la" {
		t.Errorf("ToolInput[command] = %v, want ls -la", input.ToolInput["command"])
	}
}

// TestPostToolUseHookInput tests PostToolUseHookInput struct
func TestPostToolUseHookInput(t *testing.T) {
	input := PostToolUseHookInput{
		BaseHookInput: BaseHookInput{
			SessionID: "session-123",
			Cwd:       "/working/dir",
		},
		HookEventName: HookEventPostToolUse,
		ToolName:      "Read",
		ToolInput:     map[string]interface{}{"file_path": "/test.txt"},
		ToolResponse:  "file contents here",
	}

	if input.HookEventName != HookEventPostToolUse {
		t.Errorf("HookEventName = %s, want PostToolUse", input.HookEventName)
	}
	if input.ToolResponse != "file contents here" {
		t.Errorf("ToolResponse = %v, want file contents here", input.ToolResponse)
	}
}

// TestPostToolUseFailureHookInput tests PostToolUseFailureHookInput struct
func TestPostToolUseFailureHookInput(t *testing.T) {
	input := PostToolUseFailureHookInput{
		BaseHookInput: BaseHookInput{
			SessionID: "session-123",
		},
		HookEventName: HookEventPostToolUseFailure,
		ToolName:      "Bash",
		ToolInput:     map[string]interface{}{"command": "invalid"},
		ToolUseID:     "tool-use-123",
		Error:         "command not found",
		IsInterrupt:   true,
	}

	if input.HookEventName != HookEventPostToolUseFailure {
		t.Errorf("HookEventName = %s, want PostToolUseFailure", input.HookEventName)
	}
	if input.Error != "command not found" {
		t.Errorf("Error = %s, want command not found", input.Error)
	}
	if !input.IsInterrupt {
		t.Error("IsInterrupt should be true")
	}
}

// TestUserPromptSubmitHookInput tests UserPromptSubmitHookInput struct
func TestUserPromptSubmitHookInput(t *testing.T) {
	input := UserPromptSubmitHookInput{
		BaseHookInput: BaseHookInput{
			SessionID: "session-123",
		},
		HookEventName: HookEventUserPromptSubmit,
		Prompt:        "Hello Claude",
	}

	if input.HookEventName != HookEventUserPromptSubmit {
		t.Errorf("HookEventName = %s, want UserPromptSubmit", input.HookEventName)
	}
	if input.Prompt != "Hello Claude" {
		t.Errorf("Prompt = %s, want Hello Claude", input.Prompt)
	}
}

// TestStopHookInput tests StopHookInput struct
func TestStopHookInput(t *testing.T) {
	input := StopHookInput{
		BaseHookInput: BaseHookInput{
			SessionID: "session-123",
		},
		HookEventName:  HookEventStop,
		StopHookActive: true,
	}

	if input.HookEventName != HookEventStop {
		t.Errorf("HookEventName = %s, want Stop", input.HookEventName)
	}
	if !input.StopHookActive {
		t.Error("StopHookActive should be true")
	}
}

// TestSubagentStopHookInput tests SubagentStopHookInput struct
func TestSubagentStopHookInput(t *testing.T) {
	input := SubagentStopHookInput{
		BaseHookInput: BaseHookInput{
			SessionID: "session-123",
		},
		HookEventName:  HookEventSubagentStop,
		StopHookActive: false,
	}

	if input.HookEventName != HookEventSubagentStop {
		t.Errorf("HookEventName = %s, want SubagentStop", input.HookEventName)
	}
	if input.StopHookActive {
		t.Error("StopHookActive should be false")
	}
}

// TestPreCompactHookInput tests PreCompactHookInput struct
func TestPreCompactHookInput(t *testing.T) {
	input := PreCompactHookInput{
		BaseHookInput: BaseHookInput{
			SessionID: "session-123",
		},
		HookEventName:      HookEventPreCompact,
		Trigger:            "auto",
		CustomInstructions: "Keep important context",
	}

	if input.HookEventName != HookEventPreCompact {
		t.Errorf("HookEventName = %s, want PreCompact", input.HookEventName)
	}
	if input.Trigger != "auto" {
		t.Errorf("Trigger = %s, want auto", input.Trigger)
	}
	if input.CustomInstructions != "Keep important context" {
		t.Errorf("CustomInstructions = %s, want Keep important context", input.CustomInstructions)
	}
}

// TestPreToolUseHookSpecificOutput tests PreToolUseHookSpecificOutput struct
func TestPreToolUseHookSpecificOutput(t *testing.T) {
	output := PreToolUseHookSpecificOutput{
		HookEventName:            HookEventPreToolUse,
		PermissionDecision:       PermissionDecisionAllow,
		PermissionDecisionReason: "Allowed by policy",
		UpdatedInput:             map[string]interface{}{"modified": true},
	}

	if output.HookEventName != HookEventPreToolUse {
		t.Errorf("HookEventName = %s, want PreToolUse", output.HookEventName)
	}
	if output.PermissionDecision != PermissionDecisionAllow {
		t.Errorf("PermissionDecision = %s, want allow", output.PermissionDecision)
	}
}

// TestPermissionDecision tests PermissionDecision constants
func TestPermissionDecision(t *testing.T) {
	tests := []struct {
		name     string
		decision PermissionDecision
		expected string
	}{
		{"Allow", PermissionDecisionAllow, "allow"},
		{"Deny", PermissionDecisionDeny, "deny"},
		{"Ask", PermissionDecisionAsk, "ask"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.decision) != tt.expected {
				t.Errorf("PermissionDecision %s = %s, want %s", tt.name, tt.decision, tt.expected)
			}
		})
	}
}

// TestSyncHookJSONOutput tests SyncHookJSONOutput struct
func TestSyncHookJSONOutput(t *testing.T) {
	output := SyncHookJSONOutput{
		Continue:       true,
		SuppressOutput: false,
		StopReason:     "",
		Decision:       "block",
		SystemMessage:  "Warning message",
		Reason:         "Blocked by policy",
	}

	if !output.Continue {
		t.Error("Continue should be true")
	}
	if output.Decision != "block" {
		t.Errorf("Decision = %s, want block", output.Decision)
	}
}

// TestAsyncHookJSONOutput tests AsyncHookJSONOutput struct
func TestAsyncHookJSONOutput(t *testing.T) {
	timeout := 5000
	output := AsyncHookJSONOutput{
		Async:        true,
		AsyncTimeout: &timeout,
	}

	if !output.Async {
		t.Error("Async should be true")
	}
	if output.AsyncTimeout == nil || *output.AsyncTimeout != 5000 {
		t.Errorf("AsyncTimeout = %v, want 5000", output.AsyncTimeout)
	}
}

// TestHookMatcher tests HookMatcher struct
func TestHookMatcher(t *testing.T) {
	matcher := HookMatcher{
		Matcher: "Bash|Write|Edit",
		Hooks:   []HookCallback{},
		Timeout: 60.0,
	}

	if matcher.Matcher != "Bash|Write|Edit" {
		t.Errorf("Matcher = %s, want Bash|Write|Edit", matcher.Matcher)
	}
	if matcher.Timeout != 60.0 {
		t.Errorf("Timeout = %f, want 60.0", matcher.Timeout)
	}
}

// TestHookContext tests HookContext struct
func TestHookContext(t *testing.T) {
	ctx := context.Background()
	hookCtx := HookContext{
		Context: ctx,
		Signal:  nil,
	}

	if hookCtx.Context != ctx {
		t.Error("Context should match")
	}
	if hookCtx.Signal != nil {
		t.Error("Signal should be nil")
	}
}
