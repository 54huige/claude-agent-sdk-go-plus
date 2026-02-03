package claude_agent_sdk

import (
	"testing"

	"claude-agent-sdk-go-plus/types"
)

func TestNewClaudeAgentOptions(t *testing.T) {
	opts := NewClaudeAgentOptions()

	if opts == nil {
		t.Fatal("NewClaudeAgentOptions returned nil")
	}

	// Verify it returns a valid options struct
	if opts.PermissionMode != "" {
		t.Errorf("Default PermissionMode should be empty, got %v", opts.PermissionMode)
	}
}

func TestNewClaudeSDKClient(t *testing.T) {
	tests := []struct {
		name    string
		options *types.ClaudeAgentOptions
	}{
		{
			name:    "with nil options",
			options: nil,
		},
		{
			name:    "with custom options",
			options: &types.ClaudeAgentOptions{Model: "claude-3-opus"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClaudeSDKClient(tt.options)

			if client == nil {
				t.Fatal("NewClaudeSDKClient returned nil")
			}

			if client.options == nil {
				t.Error("client.options should not be nil")
			}
		})
	}
}

func TestClaudeSDKClient_NotConnected(t *testing.T) {
	client := NewClaudeSDKClient(nil)

	// Query should return error when not connected
	err := client.Query("test", "")
	if err == nil {
		t.Error("Query() should return error when not connected")
	}

	// Interrupt should return error when not connected
	err = client.Interrupt()
	if err == nil {
		t.Error("Interrupt() should return error when not connected")
	}

	// SetPermissionMode should return error when not connected
	err = client.SetPermissionMode("default")
	if err == nil {
		t.Error("SetPermissionMode() should return error when not connected")
	}

	// SetModel should return error when not connected
	err = client.SetModel("claude-3-opus")
	if err == nil {
		t.Error("SetModel() should return error when not connected")
	}

	// GetMcpStatus should return error when not connected
	_, err = client.GetMcpStatus()
	if err == nil {
		t.Error("GetMcpStatus() should return error when not connected")
	}
}

func TestClaudeSDKClient_Disconnect_NotConnected(t *testing.T) {
	client := NewClaudeSDKClient(nil)

	// Disconnect should not panic when not connected
	err := client.Disconnect()
	if err != nil {
		t.Errorf("Disconnect() on unconnected client returned error: %v", err)
	}
}

func TestClaudeSDKClient_Close(t *testing.T) {
	client := NewClaudeSDKClient(nil)

	// Close is alias for Disconnect
	err := client.Close()
	if err != nil {
		t.Errorf("Close() on unconnected client returned error: %v", err)
	}
}

func TestPoolFunctions(t *testing.T) {
	// Test pool initialization
	err := InitPool(100)
	if err != nil {
		t.Errorf("InitPool() error = %v", err)
	}

	// Test pool capacity
	cap := PoolCap()
	if cap != 100 {
		t.Errorf("PoolCap() = %v, want 100", cap)
	}

	// Test pool free
	free := PoolFree()
	if free != 100 {
		t.Errorf("PoolFree() = %v, want 100", free)
	}

	// Test pool running
	running := PoolRunning()
	if running != 0 {
		t.Errorf("PoolRunning() = %v, want 0", running)
	}

	// Test tune pool
	TunePool(200)
	cap = PoolCap()
	if cap != 200 {
		t.Errorf("PoolCap() after TunePool(200) = %v, want 200", cap)
	}

	// Release pool
	ReleasePool()
	cap = PoolCap()
	if cap != 0 {
		t.Errorf("PoolCap() after ReleasePool() = %v, want 0", cap)
	}
}

func TestPermissionModeConstants(t *testing.T) {
	tests := []struct {
		name  string
		mode  PermissionMode
		value string
	}{
		{"Default", PermissionModeDefault, "default"},
		{"AcceptEdits", PermissionModeAcceptEdits, "acceptEdits"},
		{"Plan", PermissionModePlan, "plan"},
		{"BypassPermissions", PermissionModeBypassPermissions, "bypassPermissions"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.mode) != tt.value {
				t.Errorf("PermissionMode%s = %q, want %q", tt.name, tt.mode, tt.value)
			}
		})
	}
}

func TestTypeAliases(t *testing.T) {
	// Test that type aliases work correctly
	var _ ClaudeAgentOptions = types.ClaudeAgentOptions{}
	var _ Message = &types.AssistantMessage{}
	var _ UserMessage = types.UserMessage{}
	var _ AssistantMessage = types.AssistantMessage{}
	var _ SystemMessage = types.SystemMessage{}
	var _ ResultMessage = types.ResultMessage{}
	var _ StreamEvent = types.StreamEvent{}
	var _ TextBlock = types.TextBlock{}
	var _ ThinkingBlock = types.ThinkingBlock{}
	var _ ToolUseBlock = types.ToolUseBlock{}
	var _ ToolResultBlock = types.ToolResultBlock{}
	var _ ContentBlock = &types.TextBlock{}
	var _ AgentDefinition = types.AgentDefinition{}
	var _ SandboxSettings = types.SandboxSettings{}
	var _ McpStdioServerConfig = types.McpStdioServerConfig{}
	var _ McpSSEServerConfig = types.McpSSEServerConfig{}
	var _ McpHTTPServerConfig = types.McpHTTPServerConfig{}
}

func TestVersionConstants(t *testing.T) {
	if Version != "0.1.0" {
		t.Errorf("Version = %q, want %q", Version, "0.1.0")
	}

	if MinimumClaudeCodeVersion != "2.0.0" {
		t.Errorf("MinimumClaudeCodeVersion = %q, want %q", MinimumClaudeCodeVersion, "2.0.0")
	}
}
