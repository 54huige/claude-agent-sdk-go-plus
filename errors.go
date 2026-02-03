package claude_agent_sdk

import "fmt"

// ClaudeSDKError is the base error type for all Claude SDK errors.
type ClaudeSDKError struct {
	Message string
	Cause   error
}

func (e *ClaudeSDKError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *ClaudeSDKError) Unwrap() error {
	return e.Cause
}

// CLIConnectionError is raised when unable to connect to Claude Code.
type CLIConnectionError struct {
	ClaudeSDKError
}

// NewCLIConnectionError creates a new CLIConnectionError.
func NewCLIConnectionError(message string, cause error) *CLIConnectionError {
	return &CLIConnectionError{
		ClaudeSDKError: ClaudeSDKError{Message: message, Cause: cause},
	}
}

// CLINotFoundError is raised when Claude Code is not found or not installed.
type CLINotFoundError struct {
	ClaudeSDKError
	CLIPath string
}

// NewCLINotFoundError creates a new CLINotFoundError.
func NewCLINotFoundError(message string, cliPath string) *CLINotFoundError {
	if cliPath != "" {
		message = fmt.Sprintf("%s: %s", message, cliPath)
	}
	return &CLINotFoundError{
		ClaudeSDKError: ClaudeSDKError{Message: message},
		CLIPath:        cliPath,
	}
}

// ProcessError is raised when the CLI process fails.
type ProcessError struct {
	ClaudeSDKError
	ExitCode int
	Stderr   string
}

// NewProcessError creates a new ProcessError.
func NewProcessError(message string, exitCode int, stderr string) *ProcessError {
	if exitCode != 0 {
		message = fmt.Sprintf("%s (exit code: %d)", message, exitCode)
	}
	if stderr != "" {
		message = fmt.Sprintf("%s\nError output: %s", message, stderr)
	}
	return &ProcessError{
		ClaudeSDKError: ClaudeSDKError{Message: message},
		ExitCode:       exitCode,
		Stderr:         stderr,
	}
}

// CLIJSONDecodeError is raised when unable to decode JSON from CLI output.
type CLIJSONDecodeError struct {
	ClaudeSDKError
	Line string
}

// NewCLIJSONDecodeError creates a new CLIJSONDecodeError.
func NewCLIJSONDecodeError(line string, originalError error) *CLIJSONDecodeError {
	truncatedLine := line
	if len(line) > 100 {
		truncatedLine = line[:100] + "..."
	}
	return &CLIJSONDecodeError{
		ClaudeSDKError: ClaudeSDKError{
			Message: fmt.Sprintf("Failed to decode JSON: %s", truncatedLine),
			Cause:   originalError,
		},
		Line: line,
	}
}

// MessageParseError is raised when unable to parse a message from CLI output.
type MessageParseError struct {
	ClaudeSDKError
	Data map[string]interface{}
}

// NewMessageParseError creates a new MessageParseError.
func NewMessageParseError(message string, data map[string]interface{}) *MessageParseError {
	return &MessageParseError{
		ClaudeSDKError: ClaudeSDKError{Message: message},
		Data:           data,
	}
}
