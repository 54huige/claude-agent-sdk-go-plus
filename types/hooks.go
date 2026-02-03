// Package types provides type definitions for Claude Agent SDK.
package types

import "context"

// HookEvent defines the supported hook event types.
// Due to setup limitations, the Go SDK does not support SessionStart,
// SessionEnd, and Notification hooks.
type HookEvent string

const (
	HookEventPreToolUse        HookEvent = "PreToolUse"
	HookEventPostToolUse       HookEvent = "PostToolUse"
	HookEventPostToolUseFailure HookEvent = "PostToolUseFailure"
	HookEventUserPromptSubmit  HookEvent = "UserPromptSubmit"
	HookEventStop              HookEvent = "Stop"
	HookEventSubagentStop      HookEvent = "SubagentStop"
	HookEventPreCompact        HookEvent = "PreCompact"
)

// PermissionDecision defines the permission decision for PreToolUse hooks.
type PermissionDecision string

const (
	PermissionDecisionAllow PermissionDecision = "allow"
	PermissionDecisionDeny  PermissionDecision = "deny"
	PermissionDecisionAsk   PermissionDecision = "ask"
)

// BaseHookInput contains base fields present across many hook events.
type BaseHookInput struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Cwd            string `json:"cwd"`
	PermissionMode string `json:"permission_mode,omitempty"`
}

// PreToolUseHookInput is the input data for PreToolUse hook events.
type PreToolUseHookInput struct {
	BaseHookInput
	HookEventName HookEvent              `json:"hook_event_name"`
	ToolName      string                 `json:"tool_name"`
	ToolInput     map[string]interface{} `json:"tool_input"`
}

// PostToolUseHookInput is the input data for PostToolUse hook events.
type PostToolUseHookInput struct {
	BaseHookInput
	HookEventName HookEvent              `json:"hook_event_name"`
	ToolName      string                 `json:"tool_name"`
	ToolInput     map[string]interface{} `json:"tool_input"`
	ToolResponse  interface{}            `json:"tool_response"`
}

// PostToolUseFailureHookInput is the input data for PostToolUseFailure hook events.
type PostToolUseFailureHookInput struct {
	BaseHookInput
	HookEventName HookEvent              `json:"hook_event_name"`
	ToolName      string                 `json:"tool_name"`
	ToolInput     map[string]interface{} `json:"tool_input"`
	ToolUseID     string                 `json:"tool_use_id"`
	Error         string                 `json:"error"`
	IsInterrupt   bool                   `json:"is_interrupt,omitempty"`
}

// UserPromptSubmitHookInput is the input data for UserPromptSubmit hook events.
type UserPromptSubmitHookInput struct {
	BaseHookInput
	HookEventName HookEvent `json:"hook_event_name"`
	Prompt        string    `json:"prompt"`
}

// StopHookInput is the input data for Stop hook events.
type StopHookInput struct {
	BaseHookInput
	HookEventName  HookEvent `json:"hook_event_name"`
	StopHookActive bool      `json:"stop_hook_active"`
}

// SubagentStopHookInput is the input data for SubagentStop hook events.
type SubagentStopHookInput struct {
	BaseHookInput
	HookEventName  HookEvent `json:"hook_event_name"`
	StopHookActive bool      `json:"stop_hook_active"`
}

// PreCompactHookInput is the input data for PreCompact hook events.
type PreCompactHookInput struct {
	BaseHookInput
	HookEventName      HookEvent `json:"hook_event_name"`
	Trigger            string    `json:"trigger"` // "manual" or "auto"
	CustomInstructions string    `json:"custom_instructions,omitempty"`
}

// HookInput is a union type for all hook inputs.
// In Go, we use interface{} to represent union types.
type HookInput interface{}

// PreToolUseHookSpecificOutput is the hook-specific output for PreToolUse events.
type PreToolUseHookSpecificOutput struct {
	HookEventName            HookEvent              `json:"hookEventName"`
	PermissionDecision       PermissionDecision     `json:"permissionDecision,omitempty"`
	PermissionDecisionReason string                 `json:"permissionDecisionReason,omitempty"`
	UpdatedInput             map[string]interface{} `json:"updatedInput,omitempty"`
}

// PostToolUseHookSpecificOutput is the hook-specific output for PostToolUse events.
type PostToolUseHookSpecificOutput struct {
	HookEventName     HookEvent `json:"hookEventName"`
	AdditionalContext string    `json:"additionalContext,omitempty"`
}

// PostToolUseFailureHookSpecificOutput is the hook-specific output for PostToolUseFailure events.
type PostToolUseFailureHookSpecificOutput struct {
	HookEventName     HookEvent `json:"hookEventName"`
	AdditionalContext string    `json:"additionalContext,omitempty"`
}

// UserPromptSubmitHookSpecificOutput is the hook-specific output for UserPromptSubmit events.
type UserPromptSubmitHookSpecificOutput struct {
	HookEventName     HookEvent `json:"hookEventName"`
	AdditionalContext string    `json:"additionalContext,omitempty"`
}

// SessionStartHookSpecificOutput is the hook-specific output for SessionStart events.
type SessionStartHookSpecificOutput struct {
	HookEventName     HookEvent `json:"hookEventName"`
	AdditionalContext string    `json:"additionalContext,omitempty"`
}

// HookSpecificOutput is a union type for all hook-specific outputs.
type HookSpecificOutput interface{}

// AsyncHookJSONOutput is the async hook output that defers hook execution.
type AsyncHookJSONOutput struct {
	Async        bool `json:"async"`
	AsyncTimeout *int `json:"asyncTimeout,omitempty"`
}

// SyncHookJSONOutput is the synchronous hook output with control and decision fields.
type SyncHookJSONOutput struct {
	// Common control fields
	Continue       bool   `json:"continue,omitempty"`
	SuppressOutput bool   `json:"suppressOutput,omitempty"`
	StopReason     string `json:"stopReason,omitempty"`

	// Decision fields
	Decision      string `json:"decision,omitempty"` // "block"
	SystemMessage string `json:"systemMessage,omitempty"`
	Reason        string `json:"reason,omitempty"`

	// Hook-specific outputs
	HookSpecificOutput HookSpecificOutput `json:"hookSpecificOutput,omitempty"`
}

// HookJSONOutput is a union type for async and sync hook outputs.
type HookJSONOutput interface{}

// HookContext contains context information for hook callbacks.
type HookContext struct {
	Context context.Context
	Signal  interface{} // Future: abort signal support
}

// HookCallback is the function signature for hook callbacks.
// Parameters:
//   - input: Strongly-typed hook input with discriminated unions based on hook_event_name
//   - toolUseID: Optional tool use identifier
//   - context: Hook context with abort signal support (currently placeholder)
//
// Returns:
//   - HookJSONOutput: The hook output (async or sync)
//   - error: Any error that occurred during hook execution
type HookCallback func(input HookInput, toolUseID string, ctx HookContext) (HookJSONOutput, error)

// HookMatcher is the hook matcher configuration.
type HookMatcher struct {
	// Matcher is the string value for matching hooks.
	// For PreToolUse, the matcher can be a tool name like "Bash" or
	// a combination of tool names like "Write|MultiEdit|Edit".
	Matcher string `json:"matcher,omitempty"`

	// Hooks is a list of hook callback functions.
	Hooks []HookCallback `json:"-"`

	// Timeout in seconds for all hooks in this matcher (default: 60).
	Timeout float64 `json:"timeout,omitempty"`
}
