// Package claude_agent_sdk provides a Go SDK for Claude Agent.
//
// This SDK allows you to interact with Claude Code CLI programmatically.
// It supports both one-shot queries and interactive streaming conversations.
//
// Quick Start:
//
//	import (
//	    sdk "claude-agent-sdk-go-plus"
//	    "claude-agent-sdk-go-plus/types"
//	)
//
//	// Simple one-shot query
//	for msg := range sdk.Query(ctx, "What is 2 + 2?", nil) {
//	    if m, ok := msg.(*types.AssistantMessage); ok {
//	        for _, block := range m.Content {
//	            if tb, ok := block.(*types.TextBlock); ok {
//	                fmt.Println(tb.Text)
//	            }
//	        }
//	    }
//	}
//
//	// Interactive client
//	client := sdk.NewClaudeSDKClient(nil)
//	client.Connect(ctx, nil)
//	defer client.Close()
//
//	client.Query("Hello Claude", "")
//	for msg := range client.ReceiveResponse() {
//	    // Handle messages
//	}
package claude_agent_sdk

// Re-export types for convenience
import (
	"claude-agent-sdk-go-plus/internal/pool"
	"claude-agent-sdk-go-plus/types"
)

// Type aliases for convenience
type (
	// ClaudeAgentOptions is the configuration for Claude SDK.
	ClaudeAgentOptions = types.ClaudeAgentOptions

	// Message is the interface for all message types.
	Message = types.Message

	// UserMessage represents a user message.
	UserMessage = types.UserMessage

	// AssistantMessage represents an assistant message.
	AssistantMessage = types.AssistantMessage

	// SystemMessage represents a system message.
	SystemMessage = types.SystemMessage

	// ResultMessage represents a result message.
	ResultMessage = types.ResultMessage

	// StreamEvent represents a stream event.
	StreamEvent = types.StreamEvent

	// TextBlock represents a text content block.
	TextBlock = types.TextBlock

	// ThinkingBlock represents a thinking content block.
	ThinkingBlock = types.ThinkingBlock

	// ToolUseBlock represents a tool use content block.
	ToolUseBlock = types.ToolUseBlock

	// ToolResultBlock represents a tool result content block.
	ToolResultBlock = types.ToolResultBlock

	// ContentBlock is the interface for content blocks.
	ContentBlock = types.ContentBlock

	// PermissionMode defines permission modes.
	PermissionMode = types.PermissionMode

	// AgentDefinition represents an agent definition.
	AgentDefinition = types.AgentDefinition

	// SandboxSettings represents sandbox configuration.
	SandboxSettings = types.SandboxSettings

	// McpStdioServerConfig represents MCP stdio server config.
	McpStdioServerConfig = types.McpStdioServerConfig

	// McpSSEServerConfig represents MCP SSE server config.
	McpSSEServerConfig = types.McpSSEServerConfig

	// McpHTTPServerConfig represents MCP HTTP server config.
	McpHTTPServerConfig = types.McpHTTPServerConfig
)

// Permission mode constants
const (
	PermissionModeDefault           = types.PermissionModeDefault
	PermissionModeAcceptEdits       = types.PermissionModeAcceptEdits
	PermissionModePlan              = types.PermissionModePlan
	PermissionModeBypassPermissions = types.PermissionModeBypassPermissions
)

// NewClaudeAgentOptions creates a new ClaudeAgentOptions with default values.
func NewClaudeAgentOptions() *ClaudeAgentOptions {
	return types.NewClaudeAgentOptions()
}

// InitPool initializes the goroutine pool with the given size.
// If size is 0, a default size of 10000 is used.
// This is optional - the pool will be auto-initialized on first use.
func InitPool(size int) error {
	return pool.Init(size)
}

// ReleasePool releases the goroutine pool resources.
// Call this when shutting down the application.
func ReleasePool() {
	pool.Release()
}

// PoolRunning returns the number of running goroutines in the pool.
func PoolRunning() int {
	return pool.Running()
}

// PoolFree returns the number of available goroutines in the pool.
func PoolFree() int {
	return pool.Free()
}

// PoolCap returns the capacity of the goroutine pool.
func PoolCap() int {
	return pool.Cap()
}

// TunePool changes the capacity of the goroutine pool at runtime.
func TunePool(size int) {
	pool.Tune(size)
}
