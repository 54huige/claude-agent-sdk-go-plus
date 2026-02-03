package types

import (
	"context"
	"testing"
)

func TestNewClaudeAgentOptions(t *testing.T) {
	opts := NewClaudeAgentOptions()

	if opts == nil {
		t.Fatal("NewClaudeAgentOptions() returned nil")
	}

	// Verify default values
	if opts.PermissionMode != "" {
		t.Errorf("NewClaudeAgentOptions().PermissionMode = %q; want empty string", opts.PermissionMode)
	}

	if opts.Model != "" {
		t.Errorf("NewClaudeAgentOptions().Model = %q; want empty string", opts.Model)
	}

	if opts.MaxTurns != nil {
		t.Errorf("NewClaudeAgentOptions().MaxTurns = %v; want nil", opts.MaxTurns)
	}

	if opts.MaxBudgetUSD != nil {
		t.Errorf("NewClaudeAgentOptions().MaxBudgetUSD = %v; want nil", opts.MaxBudgetUSD)
	}

	if opts.ContinueConversation != false {
		t.Errorf("NewClaudeAgentOptions().ContinueConversation = %v; want false", opts.ContinueConversation)
	}
}

func TestClaudeAgentOptions_Fields(t *testing.T) {
	maxTurns := 10
	maxBudget := 5.0
	maxThinking := 1000
	maxBuffer := 2048

	opts := &ClaudeAgentOptions{
		Tools:                    []string{"read", "write"},
		AllowedTools:             []string{"Bash", "Read"},
		DisallowedTools:          []string{"Write"},
		SystemPrompt:             "You are a helpful assistant",
		McpServers:               map[string]interface{}{"server1": "config"},
		PermissionMode:           PermissionModeAcceptEdits,
		PermissionPromptToolName: "permission_tool",
		MaxTurns:                 &maxTurns,
		MaxBudgetUSD:             &maxBudget,
		Model:                    "claude-3-opus",
		FallbackModel:            "claude-3-sonnet",
		Betas:                    []SdkBeta{SdkBetaContext1M},
		ContinueConversation:     true,
		Resume:                   "session_123",
		Settings:                 `{"key": "value"}`,
		Sandbox:                  &SandboxSettings{Enabled: true},
		Cwd:                      "/home/user/project",
		CLIPath:                  "/usr/local/bin/claude",
		Env:                      map[string]string{"API_KEY": "secret"},
		MaxThinkingTokens:        &maxThinking,
		MaxBufferSize:            &maxBuffer,
		IncludePartialMessages:   true,
		ForkSession:              true,
		EnableFileCheckpointing:  true,
		AddDirs:                  []string{"/extra/dir"},
		SettingSources:           []SettingSource{SettingSourceUser, SettingSourceProject},
		Agents: map[string]AgentDefinition{
			"test_agent": {Description: "Test agent", Prompt: "Do something"},
		},
		Plugins: []SdkPluginConfig{
			{Type: "local", Path: "/path/to/plugin"},
		},
		OutputFormat: map[string]interface{}{"type": "json"},
		ExtraArgs:    map[string]*string{"debug": nil},
	}

	// Verify all fields are set correctly
	if len(opts.Tools.([]string)) != 2 {
		t.Errorf("Tools length = %d; want 2", len(opts.Tools.([]string)))
	}

	if opts.PermissionMode != PermissionModeAcceptEdits {
		t.Errorf("PermissionMode = %q; want %q", opts.PermissionMode, PermissionModeAcceptEdits)
	}

	if *opts.MaxTurns != 10 {
		t.Errorf("MaxTurns = %d; want 10", *opts.MaxTurns)
	}

	if *opts.MaxBudgetUSD != 5.0 {
		t.Errorf("MaxBudgetUSD = %f; want 5.0", *opts.MaxBudgetUSD)
	}

	if opts.Model != "claude-3-opus" {
		t.Errorf("Model = %q; want %q", opts.Model, "claude-3-opus")
	}

	if !opts.ContinueConversation {
		t.Error("ContinueConversation = false; want true")
	}

	if opts.Sandbox == nil || !opts.Sandbox.Enabled {
		t.Error("Sandbox.Enabled = false; want true")
	}

	if len(opts.Agents) != 1 {
		t.Errorf("Agents length = %d; want 1", len(opts.Agents))
	}

	if len(opts.Plugins) != 1 {
		t.Errorf("Plugins length = %d; want 1", len(opts.Plugins))
	}
}

func TestSystemPromptPreset(t *testing.T) {
	tests := []struct {
		name   string
		preset SystemPromptPreset
		want   SystemPromptPreset
	}{
		{
			name: "basic preset",
			preset: SystemPromptPreset{
				Type:   "preset",
				Preset: "default",
				Append: "Additional instructions",
			},
			want: SystemPromptPreset{
				Type:   "preset",
				Preset: "default",
				Append: "Additional instructions",
			},
		},
		{
			name: "empty append",
			preset: SystemPromptPreset{
				Type:   "preset",
				Preset: "coding",
			},
			want: SystemPromptPreset{
				Type:   "preset",
				Preset: "coding",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.preset.Type != tt.want.Type {
				t.Errorf("SystemPromptPreset.Type = %q; want %q", tt.preset.Type, tt.want.Type)
			}
			if tt.preset.Preset != tt.want.Preset {
				t.Errorf("SystemPromptPreset.Preset = %q; want %q", tt.preset.Preset, tt.want.Preset)
			}
			if tt.preset.Append != tt.want.Append {
				t.Errorf("SystemPromptPreset.Append = %q; want %q", tt.preset.Append, tt.want.Append)
			}
		})
	}
}

func TestToolsPreset(t *testing.T) {
	tests := []struct {
		name   string
		preset ToolsPreset
		want   ToolsPreset
	}{
		{
			name: "default preset",
			preset: ToolsPreset{
				Type:   "preset",
				Preset: "default",
			},
			want: ToolsPreset{
				Type:   "preset",
				Preset: "default",
			},
		},
		{
			name: "all preset",
			preset: ToolsPreset{
				Type:   "preset",
				Preset: "all",
			},
			want: ToolsPreset{
				Type:   "preset",
				Preset: "all",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.preset.Type != tt.want.Type {
				t.Errorf("ToolsPreset.Type = %q; want %q", tt.preset.Type, tt.want.Type)
			}
			if tt.preset.Preset != tt.want.Preset {
				t.Errorf("ToolsPreset.Preset = %q; want %q", tt.preset.Preset, tt.want.Preset)
			}
		})
	}
}

func TestStderrCallback(t *testing.T) {
	var called bool
	var receivedLine string

	callback := func(line string) {
		called = true
		receivedLine = line
	}

	opts := &ClaudeAgentOptions{
		Stderr: callback,
	}

	// Invoke the callback
	if opts.Stderr != nil {
		opts.Stderr("test line")
	}

	if !called {
		t.Error("Stderr callback was not called")
	}

	if receivedLine != "test line" {
		t.Errorf("Stderr callback received %q; want %q", receivedLine, "test line")
	}
}

func TestClaudeAgentOptions_HooksField(t *testing.T) {
	opts := &ClaudeAgentOptions{
		Hooks: map[HookEvent][]HookMatcher{
			HookEventPreToolUse: {
				{
					Matcher: "Bash|Write",
					Timeout: 30.0,
				},
			},
			HookEventPostToolUse: {
				{
					Matcher: "*",
					Timeout: 60.0,
				},
			},
		},
	}

	if len(opts.Hooks) != 2 {
		t.Errorf("Hooks length = %d; want 2", len(opts.Hooks))
	}

	preToolUseHooks := opts.Hooks[HookEventPreToolUse]
	if len(preToolUseHooks) != 1 {
		t.Errorf("PreToolUse hooks length = %d; want 1", len(preToolUseHooks))
	}

	if preToolUseHooks[0].Matcher != "Bash|Write" {
		t.Errorf("PreToolUse matcher = %s; want Bash|Write", preToolUseHooks[0].Matcher)
	}
}

func TestClaudeAgentOptions_CanUseToolField(t *testing.T) {
	opts := &ClaudeAgentOptions{
		CanUseTool: func(ctx context.Context, toolName string, input map[string]interface{}, permCtx ToolPermissionContext) (PermissionResult, error) {
			if toolName == "Bash" {
				return PermissionResultAllow{Behavior: PermissionBehaviorAllow}, nil
			}
			return PermissionResultDeny{Behavior: PermissionBehaviorDeny, Message: "Not allowed"}, nil
		},
	}

	if opts.CanUseTool == nil {
		t.Error("CanUseTool should not be nil")
	}

	// Test the callback
	result, err := opts.CanUseTool(context.Background(), "Bash", nil, ToolPermissionContext{})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if allow, ok := result.(PermissionResultAllow); !ok || allow.Behavior != PermissionBehaviorAllow {
		t.Error("expected PermissionResultAllow with allow behavior")
	}
}
