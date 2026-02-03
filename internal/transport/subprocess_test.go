package transport

import (
	"testing"

	"claude-agent-sdk-go-plus/types"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name string
		v1   string
		v2   string
		want int
	}{
		{
			name: "equal versions",
			v1:   "1.0.0",
			v2:   "1.0.0",
			want: 0,
		},
		{
			name: "v1 less than v2 major",
			v1:   "1.0.0",
			v2:   "2.0.0",
			want: -1,
		},
		{
			name: "v1 greater than v2 major",
			v1:   "2.0.0",
			v2:   "1.0.0",
			want: 1,
		},
		{
			name: "v1 less than v2 minor",
			v1:   "1.0.0",
			v2:   "1.1.0",
			want: -1,
		},
		{
			name: "v1 greater than v2 minor",
			v1:   "1.2.0",
			v2:   "1.1.0",
			want: 1,
		},
		{
			name: "v1 less than v2 patch",
			v1:   "1.0.0",
			v2:   "1.0.1",
			want: -1,
		},
		{
			name: "v1 greater than v2 patch",
			v1:   "1.0.2",
			v2:   "1.0.1",
			want: 1,
		},
		{
			name: "complex comparison",
			v1:   "2.1.3",
			v2:   "2.1.4",
			want: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := compareVersions(tt.v1, tt.v2)
			if got != tt.want {
				t.Errorf("compareVersions(%q, %q) = %v, want %v", tt.v1, tt.v2, got, tt.want)
			}
		})
	}
}

func TestNewSubprocessCLITransport(t *testing.T) {
	tests := []struct {
		name          string
		prompt        interface{}
		options       *types.ClaudeAgentOptions
		wantStreaming bool
		wantCLIPath   string
		wantCwd       string
	}{
		{
			name:          "string prompt is not streaming",
			prompt:        "Hello, Claude!",
			options:       nil,
			wantStreaming: false,
			wantCLIPath:   "",
			wantCwd:       "",
		},
		{
			name:          "channel prompt is streaming",
			prompt:        make(chan map[string]interface{}),
			options:       nil,
			wantStreaming: true,
			wantCLIPath:   "",
			wantCwd:       "",
		},
		{
			name:          "receive-only channel is streaming",
			prompt:        func() <-chan map[string]interface{} { return make(chan map[string]interface{}) }(),
			options:       nil,
			wantStreaming: true,
			wantCLIPath:   "",
			wantCwd:       "",
		},
		{
			name:   "with custom CLI path",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				CLIPath: "/custom/path/claude",
			},
			wantStreaming: false,
			wantCLIPath:   "/custom/path/claude",
			wantCwd:       "",
		},
		{
			name:   "with custom working directory",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				Cwd: "/custom/cwd",
			},
			wantStreaming: false,
			wantCLIPath:   "",
			wantCwd:       "/custom/cwd",
		},
		{
			name:   "with custom max buffer size",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				MaxBufferSize: intPtr(2048),
			},
			wantStreaming: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := NewSubprocessCLITransport(tt.prompt, tt.options)

			if transport == nil {
				t.Fatal("NewSubprocessCLITransport returned nil")
			}

			if transport.isStreaming != tt.wantStreaming {
				t.Errorf("isStreaming = %v, want %v", transport.isStreaming, tt.wantStreaming)
			}

			if transport.cliPath != tt.wantCLIPath {
				t.Errorf("cliPath = %v, want %v", transport.cliPath, tt.wantCLIPath)
			}

			if transport.cwd != tt.wantCwd {
				t.Errorf("cwd = %v, want %v", transport.cwd, tt.wantCwd)
			}

			if transport.messagesChan == nil {
				t.Error("messagesChan should not be nil")
			}
		})
	}
}

func intPtr(i int) *int {
	return &i
}

func float64Ptr(f float64) *float64 {
	return &f
}

func stringPtr(s string) *string {
	return &s
}

func TestBuildCommand(t *testing.T) {
	tests := []struct {
		name        string
		prompt      interface{}
		options     *types.ClaudeAgentOptions
		wantContain []string
		wantExclude []string
	}{
		{
			name:    "basic command with string prompt",
			prompt:  "Hello",
			options: nil,
			wantContain: []string{
				"--output-format", "stream-json",
				"--verbose",
				"--system-prompt", "",
				"--setting-sources", "",
				"--print", "--", "Hello",
			},
		},
		{
			name:   "with system prompt string",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				SystemPrompt: "You are a helpful assistant",
			},
			wantContain: []string{
				"--system-prompt", "You are a helpful assistant",
			},
		},
		{
			name:   "with model",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				Model: "claude-3-opus",
			},
			wantContain: []string{
				"--model", "claude-3-opus",
			},
		},
		{
			name:   "with max turns",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				MaxTurns: intPtr(10),
			},
			wantContain: []string{
				"--max-turns", "10",
			},
		},
		{
			name:   "with permission mode",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				PermissionMode: types.PermissionModeDefault,
			},
			wantContain: []string{
				"--permission-mode", "default",
			},
		},
		{
			name:   "with continue conversation",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				ContinueConversation: true,
			},
			wantContain: []string{
				"--continue",
			},
		},
		{
			name:   "with resume",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				Resume: "session-123",
			},
			wantContain: []string{
				"--resume", "session-123",
			},
		},
		{
			name:   "with allowed tools",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				AllowedTools: []string{"Read", "Write"},
			},
			wantContain: []string{
				"--allowedTools", "Read,Write",
			},
		},
		{
			name:   "with disallowed tools",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				DisallowedTools: []string{"Bash"},
			},
			wantContain: []string{
				"--disallowedTools", "Bash",
			},
		},
		{
			name:   "streaming mode uses input-format",
			prompt: make(chan map[string]interface{}),
			options: &types.ClaudeAgentOptions{},
			wantContain: []string{
				"--input-format", "stream-json",
			},
			wantExclude: []string{
				"--print",
			},
		},
		{
			name:   "with betas",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				Betas: []types.SdkBeta{types.SdkBetaContext1M},
			},
			wantContain: []string{
				"--betas", "context-1m-2025-08-07",
			},
		},
		{
			name:   "with fallback model",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				FallbackModel: "claude-3-haiku",
			},
			wantContain: []string{
				"--fallback-model", "claude-3-haiku",
			},
		},
		{
			name:   "with max budget",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				MaxBudgetUSD: float64Ptr(5.0),
			},
			wantContain: []string{
				"--max-budget-usd",
			},
		},
		{
			name:   "with add dirs",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				AddDirs: []string{"/path/to/dir1", "/path/to/dir2"},
			},
			wantContain: []string{
				"--add-dir", "/path/to/dir1",
				"--add-dir", "/path/to/dir2",
			},
		},
		{
			name:   "with include partial messages",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				IncludePartialMessages: true,
			},
			wantContain: []string{
				"--include-partial-messages",
			},
		},
		{
			name:   "with fork session",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				ForkSession: true,
			},
			wantContain: []string{
				"--fork-session",
			},
		},
		{
			name:   "with extra args",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				ExtraArgs: map[string]*string{
					"custom-flag": stringPtr("value"),
				},
			},
			wantContain: []string{
				"--custom-flag", "value",
			},
		},
		{
			name:   "with extra args no value",
			prompt: "test",
			options: &types.ClaudeAgentOptions{
				ExtraArgs: map[string]*string{
					"flag-only": nil,
				},
			},
			wantContain: []string{
				"--flag-only",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := NewSubprocessCLITransport(tt.prompt, tt.options)
			transport.cliPath = "/path/to/claude"

			cmd := transport.buildCommand()

			// Check that all expected strings are present
			for _, want := range tt.wantContain {
				found := false
				for _, arg := range cmd {
					if arg == want {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("buildCommand() missing expected arg %q, got %v", want, cmd)
				}
			}

			// Check that excluded strings are not present
			for _, exclude := range tt.wantExclude {
				for _, arg := range cmd {
					if arg == exclude {
						t.Errorf("buildCommand() should not contain %q, got %v", exclude, cmd)
					}
				}
			}
		})
	}
}

func TestBuildSettingsValue(t *testing.T) {
	tests := []struct {
		name    string
		options *types.ClaudeAgentOptions
		want    string
	}{
		{
			name:    "nil options returns empty",
			options: nil,
			want:    "",
		},
		{
			name:    "no settings or sandbox returns empty",
			options: &types.ClaudeAgentOptions{},
			want:    "",
		},
		{
			name: "settings path only",
			options: &types.ClaudeAgentOptions{
				Settings: "/path/to/settings.json",
			},
			want: "/path/to/settings.json",
		},
		{
			name: "sandbox only",
			options: &types.ClaudeAgentOptions{
				Sandbox: &types.SandboxSettings{
					Enabled: true,
				},
			},
			want: `{"sandbox":{"enabled":true}}`,
		},
		{
			name: "settings JSON with sandbox",
			options: &types.ClaudeAgentOptions{
				Settings: `{"key":"value"}`,
				Sandbox: &types.SandboxSettings{
					Enabled: true,
				},
			},
			want: "", // Will contain both but order may vary
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := NewSubprocessCLITransport("test", tt.options)
			got := transport.buildSettingsValue()

			// For the combined case, just check it's not empty and contains expected parts
			if tt.name == "settings JSON with sandbox" {
				if got == "" {
					t.Error("buildSettingsValue() returned empty for combined settings")
				}
				if !contains(got, "sandbox") {
					t.Errorf("buildSettingsValue() should contain 'sandbox', got %q", got)
				}
				return
			}

			if got != tt.want {
				t.Errorf("buildSettingsValue() = %q, want %q", got, tt.want)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestIsReady(t *testing.T) {
	tests := []struct {
		name      string
		setReady  bool
		wantReady bool
	}{
		{
			name:      "new transport is not ready",
			setReady:  false,
			wantReady: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := NewSubprocessCLITransport("test", nil)

			if got := transport.IsReady(); got != tt.wantReady {
				t.Errorf("IsReady() = %v, want %v", got, tt.wantReady)
			}
		})
	}
}

func TestReadMessages(t *testing.T) {
	transport := NewSubprocessCLITransport("test", nil)

	ch := transport.ReadMessages()
	if ch == nil {
		t.Error("ReadMessages() returned nil channel")
	}

	// Verify it's the same channel
	if ch != transport.messagesChan {
		t.Error("ReadMessages() should return the internal messagesChan")
	}
}

func TestClose_NotConnected(t *testing.T) {
	transport := NewSubprocessCLITransport("test", nil)

	// Close should not panic on unconnected transport
	err := transport.Close()
	if err != nil {
		t.Errorf("Close() on unconnected transport returned error: %v", err)
	}

	if transport.IsReady() {
		t.Error("IsReady() should be false after Close()")
	}
}

func TestEndInput_NotConnected(t *testing.T) {
	transport := NewSubprocessCLITransport("test", nil)

	// EndInput should not panic on unconnected transport
	err := transport.EndInput()
	if err != nil {
		t.Errorf("EndInput() on unconnected transport returned error: %v", err)
	}
}

func TestWrite_NotReady(t *testing.T) {
	transport := NewSubprocessCLITransport("test", nil)

	err := transport.Write("test data")
	if err == nil {
		t.Error("Write() on unready transport should return error")
	}
}

func TestDefaultConstants(t *testing.T) {
	if defaultMaxBufferSize != 1024*1024 {
		t.Errorf("defaultMaxBufferSize = %v, want %v", defaultMaxBufferSize, 1024*1024)
	}

	if minimumCLIVersion != "2.0.0" {
		t.Errorf("minimumCLIVersion = %v, want %v", minimumCLIVersion, "2.0.0")
	}

	if Version != "0.1.0" {
		t.Errorf("Version = %v, want %v", Version, "0.1.0")
	}
}
