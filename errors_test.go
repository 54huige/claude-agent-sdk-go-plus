package claude_agent_sdk

import (
	"errors"
	"strings"
	"testing"
)

func TestClaudeSDKError(t *testing.T) {
	tests := []struct {
		name       string
		message    string
		cause      error
		wantMsg    string
		wantUnwrap error
	}{
		{
			name:       "error without cause",
			message:    "something went wrong",
			cause:      nil,
			wantMsg:    "something went wrong",
			wantUnwrap: nil,
		},
		{
			name:       "error with cause",
			message:    "operation failed",
			cause:      errors.New("underlying error"),
			wantMsg:    "operation failed: underlying error",
			wantUnwrap: errors.New("underlying error"),
		},
		{
			name:       "empty message",
			message:    "",
			cause:      nil,
			wantMsg:    "",
			wantUnwrap: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &ClaudeSDKError{
				Message: tt.message,
				Cause:   tt.cause,
			}

			if got := err.Error(); got != tt.wantMsg {
				t.Errorf("ClaudeSDKError.Error() = %q; want %q", got, tt.wantMsg)
			}

			unwrapped := err.Unwrap()
			if tt.wantUnwrap == nil {
				if unwrapped != nil {
					t.Errorf("ClaudeSDKError.Unwrap() = %v; want nil", unwrapped)
				}
			} else {
				if unwrapped == nil {
					t.Errorf("ClaudeSDKError.Unwrap() = nil; want %v", tt.wantUnwrap)
				}
			}
		})
	}
}

func TestNewCLIConnectionError(t *testing.T) {
	tests := []struct {
		name    string
		message string
		cause   error
	}{
		{
			name:    "basic connection error",
			message: "failed to connect to CLI",
			cause:   nil,
		},
		{
			name:    "connection error with cause",
			message: "connection refused",
			cause:   errors.New("dial tcp: connection refused"),
		},
		{
			name:    "timeout error",
			message: "connection timeout",
			cause:   errors.New("context deadline exceeded"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewCLIConnectionError(tt.message, tt.cause)

			if err == nil {
				t.Fatal("NewCLIConnectionError() returned nil")
			}

			// Check embedded ClaudeSDKError.Message
			if err.ClaudeSDKError.Message != tt.message {
				t.Errorf("CLIConnectionError.Message = %q; want %q", err.ClaudeSDKError.Message, tt.message)
			}

			if tt.cause != nil && err.ClaudeSDKError.Cause == nil {
				t.Error("CLIConnectionError.Cause = nil; want non-nil")
			}

			// Verify Error() method works
			errStr := err.Error()
			if !strings.Contains(errStr, tt.message) {
				t.Errorf("Error() = %q; should contain %q", errStr, tt.message)
			}
		})
	}
}

func TestNewCLINotFoundError(t *testing.T) {
	tests := []struct {
		name        string
		message     string
		cliPath     string
		wantContain string
	}{
		{
			name:        "default path",
			message:     "Claude CLI not found",
			cliPath:     "/usr/local/bin/claude",
			wantContain: "Claude CLI not found",
		},
		{
			name:        "custom path",
			message:     "CLI binary missing",
			cliPath:     "/home/user/.local/bin/claude",
			wantContain: "CLI binary missing",
		},
		{
			name:        "empty path",
			message:     "CLI not found in PATH",
			cliPath:     "",
			wantContain: "CLI not found in PATH",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewCLINotFoundError(tt.message, tt.cliPath)

			if err == nil {
				t.Fatal("NewCLINotFoundError() returned nil")
			}

			if err.CLIPath != tt.cliPath {
				t.Errorf("CLINotFoundError.CLIPath = %q; want %q", err.CLIPath, tt.cliPath)
			}

			// Verify Error() contains the message
			errStr := err.Error()
			if !strings.Contains(errStr, tt.wantContain) {
				t.Errorf("Error() = %q; should contain %q", errStr, tt.wantContain)
			}

			// If path is provided, it should be in the error message
			if tt.cliPath != "" && !strings.Contains(errStr, tt.cliPath) {
				t.Errorf("Error() = %q; should contain path %q", errStr, tt.cliPath)
			}
		})
	}
}

func TestNewProcessError(t *testing.T) {
	tests := []struct {
		name         string
		message      string
		exitCode     int
		stderr       string
		wantContains []string
	}{
		{
			name:         "exit code 1",
			message:      "process exited with error",
			exitCode:     1,
			stderr:       "Error: invalid argument",
			wantContains: []string{"process exited with error", "exit code: 1", "Error: invalid argument"},
		},
		{
			name:         "exit code 127",
			message:      "command not found",
			exitCode:     127,
			stderr:       "bash: claude: command not found",
			wantContains: []string{"command not found", "exit code: 127"},
		},
		{
			name:         "exit code 0 with stderr",
			message:      "process completed with warnings",
			exitCode:     0,
			stderr:       "Warning: deprecated option used",
			wantContains: []string{"process completed with warnings", "Warning: deprecated option used"},
		},
		{
			name:         "empty stderr",
			message:      "process failed",
			exitCode:     2,
			stderr:       "",
			wantContains: []string{"process failed", "exit code: 2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewProcessError(tt.message, tt.exitCode, tt.stderr)

			if err == nil {
				t.Fatal("NewProcessError() returned nil")
			}

			if err.ExitCode != tt.exitCode {
				t.Errorf("ProcessError.ExitCode = %d; want %d", err.ExitCode, tt.exitCode)
			}

			if err.Stderr != tt.stderr {
				t.Errorf("ProcessError.Stderr = %q; want %q", err.Stderr, tt.stderr)
			}

			// Verify Error() contains expected strings
			errStr := err.Error()
			for _, want := range tt.wantContains {
				if !strings.Contains(errStr, want) {
					t.Errorf("Error() = %q; should contain %q", errStr, want)
				}
			}
		})
	}
}

func TestNewCLIJSONDecodeError(t *testing.T) {
	tests := []struct {
		name          string
		line          string
		originalError error
	}{
		{
			name:          "invalid JSON",
			line:          "{invalid json}",
			originalError: errors.New("invalid character 'i' looking for beginning of object key string"),
		},
		{
			name:          "truncated JSON",
			line:          `{"type": "message", "content":`,
			originalError: errors.New("unexpected end of JSON input"),
		},
		{
			name:          "empty line",
			line:          "",
			originalError: errors.New("unexpected end of JSON input"),
		},
		{
			name:          "very long line gets truncated",
			line:          strings.Repeat("x", 200),
			originalError: errors.New("parse error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewCLIJSONDecodeError(tt.line, tt.originalError)

			if err == nil {
				t.Fatal("NewCLIJSONDecodeError() returned nil")
			}

			if err.Line != tt.line {
				t.Errorf("CLIJSONDecodeError.Line = %q; want %q", err.Line, tt.line)
			}

			// Verify cause is set
			if err.ClaudeSDKError.Cause == nil {
				t.Error("CLIJSONDecodeError.Cause should not be nil")
			}

			// Verify Error() contains "Failed to decode JSON"
			errStr := err.Error()
			if !strings.Contains(errStr, "Failed to decode JSON") {
				t.Errorf("Error() = %q; should contain 'Failed to decode JSON'", errStr)
			}

			// For long lines, verify truncation
			if len(tt.line) > 100 {
				if !strings.Contains(errStr, "...") {
					t.Errorf("Error() = %q; should contain '...' for truncated line", errStr)
				}
			}
		})
	}
}

func TestNewMessageParseError(t *testing.T) {
	tests := []struct {
		name    string
		message string
		data    map[string]interface{}
	}{
		{
			name:    "unknown message type",
			message: "unknown message type: foo",
			data:    map[string]interface{}{"type": "foo"},
		},
		{
			name:    "missing required field",
			message: "missing required field: content",
			data:    map[string]interface{}{"type": "assistant"},
		},
		{
			name:    "nil data",
			message: "cannot parse nil data",
			data:    nil,
		},
		{
			name:    "empty data",
			message: "empty message data",
			data:    map[string]interface{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewMessageParseError(tt.message, tt.data)

			if err == nil {
				t.Fatal("NewMessageParseError() returned nil")
			}

			if err.ClaudeSDKError.Message != tt.message {
				t.Errorf("MessageParseError.Message = %q; want %q", err.ClaudeSDKError.Message, tt.message)
			}

			// Verify Error() returns the message
			if err.Error() != tt.message {
				t.Errorf("Error() = %q; want %q", err.Error(), tt.message)
			}
		})
	}
}

func TestErrorUnwrapping(t *testing.T) {
	originalErr := errors.New("original error")

	t.Run("CLIConnectionError unwrap", func(t *testing.T) {
		err := NewCLIConnectionError("connection failed", originalErr)
		if !errors.Is(err, originalErr) {
			t.Error("errors.Is(err, originalErr) = false; want true")
		}
	})

	t.Run("CLIJSONDecodeError unwrap", func(t *testing.T) {
		err := NewCLIJSONDecodeError("bad json", originalErr)
		if !errors.Is(err, originalErr) {
			t.Error("errors.Is(err, originalErr) = false; want true")
		}
	})
}

func TestErrorTypeAssertions(t *testing.T) {
	t.Run("CLIConnectionError", func(t *testing.T) {
		err := NewCLIConnectionError("test", nil)
		var target *CLIConnectionError
		if !errors.As(err, &target) {
			t.Error("errors.As() failed for CLIConnectionError")
		}
	})

	t.Run("CLINotFoundError", func(t *testing.T) {
		err := NewCLINotFoundError("test", "/path")
		var target *CLINotFoundError
		if !errors.As(err, &target) {
			t.Error("errors.As() failed for CLINotFoundError")
		}
	})

	t.Run("ProcessError", func(t *testing.T) {
		err := NewProcessError("test", 1, "stderr")
		var target *ProcessError
		if !errors.As(err, &target) {
			t.Error("errors.As() failed for ProcessError")
		}
	})

	t.Run("CLIJSONDecodeError", func(t *testing.T) {
		err := NewCLIJSONDecodeError("line", errors.New("cause"))
		var target *CLIJSONDecodeError
		if !errors.As(err, &target) {
			t.Error("errors.As() failed for CLIJSONDecodeError")
		}
	})

	t.Run("MessageParseError", func(t *testing.T) {
		err := NewMessageParseError("test", nil)
		var target *MessageParseError
		if !errors.As(err, &target) {
			t.Error("errors.As() failed for MessageParseError")
		}
	})
}
