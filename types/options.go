package types

import "io"

// SystemPromptPreset represents a system prompt preset configuration.
type SystemPromptPreset struct {
	Type   string `json:"type"`   // Must be "preset"
	Preset string `json:"preset"` // e.g., "claude_code"
	Append string `json:"append,omitempty"`
}

// ToolsPreset represents a tools preset configuration.
type ToolsPreset struct {
	Type   string `json:"type"`   // Must be "preset"
	Preset string `json:"preset"` // e.g., "claude_code"
}

// ClaudeAgentOptions represents query options for Claude SDK.
type ClaudeAgentOptions struct {
	// Tools configuration
	Tools         interface{} `json:"tools,omitempty"`          // []string or ToolsPreset
	AllowedTools  []string    `json:"allowed_tools,omitempty"`
	DisallowedTools []string  `json:"disallowed_tools,omitempty"`

	// System prompt configuration
	SystemPrompt interface{} `json:"system_prompt,omitempty"` // string or SystemPromptPreset

	// MCP servers configuration
	// Can be map[string]McpServerConfig or string (file path)
	McpServers interface{} `json:"mcp_servers,omitempty"`

	// Permission settings
	PermissionMode           PermissionMode `json:"permission_mode,omitempty"`
	PermissionPromptToolName string         `json:"permission_prompt_tool_name,omitempty"`

	// Session settings
	ContinueConversation bool   `json:"continue_conversation,omitempty"`
	Resume               string `json:"resume,omitempty"`
	ForkSession          bool   `json:"fork_session,omitempty"`

	// Limits
	MaxTurns     *int     `json:"max_turns,omitempty"`
	MaxBudgetUSD *float64 `json:"max_budget_usd,omitempty"`

	// Model settings
	Model         string `json:"model,omitempty"`
	FallbackModel string `json:"fallback_model,omitempty"`

	// Beta features
	Betas []SdkBeta `json:"betas,omitempty"`

	// Working directory and CLI path
	Cwd     string `json:"cwd,omitempty"`
	CLIPath string `json:"cli_path,omitempty"`

	// Settings
	Settings       string          `json:"settings,omitempty"`
	SettingSources []SettingSource `json:"setting_sources,omitempty"`
	AddDirs        []string        `json:"add_dirs,omitempty"`

	// Environment variables
	Env map[string]string `json:"env,omitempty"`

	// Extra CLI arguments
	ExtraArgs map[string]*string `json:"extra_args,omitempty"`

	// Buffer settings
	MaxBufferSize *int `json:"max_buffer_size,omitempty"`

	// Debug output (deprecated, use Stderr callback)
	DebugStderr io.Writer `json:"-"`

	// Stderr callback for CLI output
	Stderr func(string) `json:"-"`

	// User identifier
	User string `json:"user,omitempty"`

	// Streaming settings
	IncludePartialMessages bool `json:"include_partial_messages,omitempty"`

	// Agent definitions
	Agents map[string]AgentDefinition `json:"agents,omitempty"`

	// Sandbox configuration
	Sandbox *SandboxSettings `json:"sandbox,omitempty"`

	// Plugin configurations
	Plugins []SdkPluginConfig `json:"plugins,omitempty"`

	// Thinking tokens limit
	MaxThinkingTokens *int `json:"max_thinking_tokens,omitempty"`

	// Output format for structured outputs
	OutputFormat map[string]interface{} `json:"output_format,omitempty"`

	// File checkpointing
	EnableFileCheckpointing bool `json:"enable_file_checkpointing,omitempty"`

	// Tool permission callback
	CanUseTool CanUseTool `json:"-"`

	// Hook configurations
	Hooks map[HookEvent][]HookMatcher `json:"-"`
}

// NewClaudeAgentOptions creates a new ClaudeAgentOptions with default values.
func NewClaudeAgentOptions() *ClaudeAgentOptions {
	return &ClaudeAgentOptions{}
}
