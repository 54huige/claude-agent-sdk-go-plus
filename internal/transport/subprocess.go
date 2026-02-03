package transport

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"claude-agent-sdk-go-plus/types"
)

const (
	defaultMaxBufferSize = 1024 * 1024 // 1MB buffer limit
	minimumCLIVersion    = "2.0.0"
)

// cmdLengthLimit is the platform-specific command line length limit.
var cmdLengthLimit = func() int {
	if runtime.GOOS == "windows" {
		return 8000 // Windows cmd.exe limit
	}
	return 100000
}()

// SubprocessCLITransport implements Transport using Claude Code CLI subprocess.
type SubprocessCLITransport struct {
	prompt        interface{} // string or chan map[string]interface{}
	isStreaming   bool
	options       *types.ClaudeAgentOptions
	cliPath       string
	cwd           string
	maxBufferSize int

	cmd          *exec.Cmd
	stdin        io.WriteCloser
	stdout       io.ReadCloser
	stderr       io.ReadCloser
	ready        bool
	closed       atomic.Bool
	exitError    error
	tempFiles    []string
	writeMu      sync.Mutex
	messagesChan chan map[string]interface{}
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
}

// NewSubprocessCLITransport creates a new SubprocessCLITransport.
func NewSubprocessCLITransport(prompt interface{}, options *types.ClaudeAgentOptions) *SubprocessCLITransport {
	_, isStreaming := prompt.(<-chan map[string]interface{})
	if _, ok := prompt.(chan map[string]interface{}); ok {
		isStreaming = true
	}
	if _, ok := prompt.(string); ok {
		isStreaming = false
	}

	cliPath := ""
	if options != nil && options.CLIPath != "" {
		cliPath = options.CLIPath
	}

	cwd := ""
	if options != nil && options.Cwd != "" {
		cwd = options.Cwd
	}

	maxBufferSize := defaultMaxBufferSize
	if options != nil && options.MaxBufferSize != nil {
		maxBufferSize = *options.MaxBufferSize
	}

	return &SubprocessCLITransport{
		prompt:        prompt,
		isStreaming:   isStreaming,
		options:       options,
		cliPath:       cliPath,
		cwd:           cwd,
		maxBufferSize: maxBufferSize,
		messagesChan:  make(chan map[string]interface{}, 100),
	}
}

// findCLI finds the Claude Code CLI binary.
func (t *SubprocessCLITransport) findCLI() (string, error) {
	// First check if cli_path is provided
	if t.cliPath != "" {
		return t.cliPath, nil
	}

	// Check for bundled CLI
	if bundled := t.findBundledCLI(); bundled != "" {
		return bundled, nil
	}

	// Fall back to system-wide search
	if cli, err := exec.LookPath("claude"); err == nil {
		return cli, nil
	}

	// Check common locations
	homeDir, _ := os.UserHomeDir()
	locations := []string{
		filepath.Join(homeDir, ".npm-global", "bin", "claude"),
		"/usr/local/bin/claude",
		filepath.Join(homeDir, ".local", "bin", "claude"),
		filepath.Join(homeDir, "node_modules", ".bin", "claude"),
		filepath.Join(homeDir, ".yarn", "bin", "claude"),
		filepath.Join(homeDir, ".claude", "local", "claude"),
	}

	for _, path := range locations {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}

	return "", fmt.Errorf("Claude Code not found. Install with:\n" +
		"  npm install -g @anthropic-ai/claude-code\n\n" +
		"If already installed locally, try:\n" +
		"  export PATH=\"$HOME/node_modules/.bin:$PATH\"\n\n" +
		"Or provide the path via ClaudeAgentOptions:\n" +
		"  ClaudeAgentOptions{CLIPath: \"/path/to/claude\"}")
}

// findBundledCLI finds bundled CLI binary if it exists.
func (t *SubprocessCLITransport) findBundledCLI() string {
	cliName := "claude"
	if runtime.GOOS == "windows" {
		cliName = "claude.exe"
	}

	// Get the path relative to this package
	// This would need to be adjusted based on actual bundling strategy
	execPath, err := os.Executable()
	if err != nil {
		return ""
	}

	bundledPath := filepath.Join(filepath.Dir(execPath), "_bundled", cliName)
	if info, err := os.Stat(bundledPath); err == nil && !info.IsDir() {
		return bundledPath
	}

	return ""
}

// buildCommand builds the CLI command with arguments.
func (t *SubprocessCLITransport) buildCommand() []string {
	cmd := []string{t.cliPath, "--output-format", "stream-json", "--verbose"}

	opts := t.options
	if opts == nil {
		opts = &types.ClaudeAgentOptions{}
	}

	// System prompt
	if opts.SystemPrompt == nil {
		cmd = append(cmd, "--system-prompt", "")
	} else if sp, ok := opts.SystemPrompt.(string); ok {
		cmd = append(cmd, "--system-prompt", sp)
	} else if preset, ok := opts.SystemPrompt.(types.SystemPromptPreset); ok {
		if preset.Type == "preset" && preset.Append != "" {
			cmd = append(cmd, "--append-system-prompt", preset.Append)
		}
	}

	// Tools
	if opts.Tools != nil {
		if tools, ok := opts.Tools.([]string); ok {
			if len(tools) == 0 {
				cmd = append(cmd, "--tools", "")
			} else {
				cmd = append(cmd, "--tools", strings.Join(tools, ","))
			}
		} else if _, ok := opts.Tools.(types.ToolsPreset); ok {
			cmd = append(cmd, "--tools", "default")
		}
	}

	if len(opts.AllowedTools) > 0 {
		cmd = append(cmd, "--allowedTools", strings.Join(opts.AllowedTools, ","))
	}

	if opts.MaxTurns != nil {
		cmd = append(cmd, "--max-turns", fmt.Sprintf("%d", *opts.MaxTurns))
	}

	if opts.MaxBudgetUSD != nil {
		cmd = append(cmd, "--max-budget-usd", fmt.Sprintf("%f", *opts.MaxBudgetUSD))
	}

	if len(opts.DisallowedTools) > 0 {
		cmd = append(cmd, "--disallowedTools", strings.Join(opts.DisallowedTools, ","))
	}

	if opts.Model != "" {
		cmd = append(cmd, "--model", opts.Model)
	}

	if opts.FallbackModel != "" {
		cmd = append(cmd, "--fallback-model", opts.FallbackModel)
	}

	if len(opts.Betas) > 0 {
		betas := make([]string, len(opts.Betas))
		for i, b := range opts.Betas {
			betas[i] = string(b)
		}
		cmd = append(cmd, "--betas", strings.Join(betas, ","))
	}

	if opts.PermissionPromptToolName != "" {
		cmd = append(cmd, "--permission-prompt-tool", opts.PermissionPromptToolName)
	}

	if opts.PermissionMode != "" {
		cmd = append(cmd, "--permission-mode", string(opts.PermissionMode))
	}

	if opts.ContinueConversation {
		cmd = append(cmd, "--continue")
	}

	if opts.Resume != "" {
		cmd = append(cmd, "--resume", opts.Resume)
	}

	// Settings
	settingsValue := t.buildSettingsValue()
	if settingsValue != "" {
		cmd = append(cmd, "--settings", settingsValue)
	}

	// Add directories
	for _, dir := range opts.AddDirs {
		cmd = append(cmd, "--add-dir", dir)
	}

	// MCP servers
	if opts.McpServers != nil {
		if servers, ok := opts.McpServers.(map[string]interface{}); ok {
			serversJSON, err := json.Marshal(map[string]interface{}{"mcpServers": servers})
			if err == nil {
				cmd = append(cmd, "--mcp-config", string(serversJSON))
			}
		} else if path, ok := opts.McpServers.(string); ok {
			cmd = append(cmd, "--mcp-config", path)
		}
	}

	if opts.IncludePartialMessages {
		cmd = append(cmd, "--include-partial-messages")
	}

	if opts.ForkSession {
		cmd = append(cmd, "--fork-session")
	}

	// Agents
	if len(opts.Agents) > 0 {
		agentsJSON, err := json.Marshal(opts.Agents)
		if err == nil {
			cmd = append(cmd, "--agents", string(agentsJSON))
		}
	}

	// Setting sources
	if opts.SettingSources != nil {
		sources := make([]string, len(opts.SettingSources))
		for i, s := range opts.SettingSources {
			sources[i] = string(s)
		}
		cmd = append(cmd, "--setting-sources", strings.Join(sources, ","))
	} else {
		cmd = append(cmd, "--setting-sources", "")
	}

	// Plugins
	for _, plugin := range opts.Plugins {
		if plugin.Type == "local" {
			cmd = append(cmd, "--plugin-dir", plugin.Path)
		}
	}

	// Extra args
	for flag, value := range opts.ExtraArgs {
		if value == nil {
			cmd = append(cmd, "--"+flag)
		} else {
			cmd = append(cmd, "--"+flag, *value)
		}
	}

	if opts.MaxThinkingTokens != nil {
		cmd = append(cmd, "--max-thinking-tokens", fmt.Sprintf("%d", *opts.MaxThinkingTokens))
	}

	// Output format
	if opts.OutputFormat != nil {
		if opts.OutputFormat["type"] == "json_schema" {
			if schema, ok := opts.OutputFormat["schema"]; ok {
				schemaJSON, err := json.Marshal(schema)
				if err == nil {
					cmd = append(cmd, "--json-schema", string(schemaJSON))
				}
			}
		}
	}

	// Prompt handling - must come after all flags
	if t.isStreaming {
		cmd = append(cmd, "--input-format", "stream-json")
	} else {
		if prompt, ok := t.prompt.(string); ok {
			cmd = append(cmd, "--print", "--", prompt)
		}
	}

	return cmd
}

// buildSettingsValue builds settings value, merging sandbox settings if provided.
func (t *SubprocessCLITransport) buildSettingsValue() string {
	opts := t.options
	if opts == nil {
		return ""
	}

	hasSettings := opts.Settings != ""
	hasSandbox := opts.Sandbox != nil

	if !hasSettings && !hasSandbox {
		return ""
	}

	// If only settings path and no sandbox, pass through as-is
	if hasSettings && !hasSandbox {
		return opts.Settings
	}

	// If we have sandbox settings, we need to merge into a JSON object
	settingsObj := make(map[string]interface{})

	if hasSettings {
		settingsStr := strings.TrimSpace(opts.Settings)
		if strings.HasPrefix(settingsStr, "{") && strings.HasSuffix(settingsStr, "}") {
			json.Unmarshal([]byte(settingsStr), &settingsObj)
		}
	}

	if hasSandbox {
		settingsObj["sandbox"] = opts.Sandbox
	}

	result, err := json.Marshal(settingsObj)
	if err != nil {
		return ""
	}
	return string(result)
}

// Connect starts the subprocess.
func (t *SubprocessCLITransport) Connect(ctx context.Context) error {
	if t.cmd != nil {
		return nil
	}

	// Find CLI
	cliPath, err := t.findCLI()
	if err != nil {
		return err
	}
	t.cliPath = cliPath

	// Check version (optional)
	if os.Getenv("CLAUDE_AGENT_SDK_SKIP_VERSION_CHECK") == "" {
		t.checkClaudeVersion()
	}

	// Build command
	args := t.buildCommand()

	// Create context with cancel
	t.ctx, t.cancel = context.WithCancel(ctx)

	// Create command
	t.cmd = exec.CommandContext(t.ctx, args[0], args[1:]...)

	// Set working directory
	if t.cwd != "" {
		t.cmd.Dir = t.cwd
	}

	// Set environment
	env := os.Environ()
	env = append(env, "CLAUDE_CODE_ENTRYPOINT=sdk-go")
	env = append(env, "CLAUDE_AGENT_SDK_VERSION="+Version)

	if t.options != nil {
		for k, v := range t.options.Env {
			env = append(env, k+"="+v)
		}
		if t.options.EnableFileCheckpointing {
			env = append(env, "CLAUDE_CODE_ENABLE_SDK_FILE_CHECKPOINTING=true")
		}
	}

	if t.cwd != "" {
		env = append(env, "PWD="+t.cwd)
	}

	t.cmd.Env = env

	// Setup pipes
	var err2 error
	t.stdin, err2 = t.cmd.StdinPipe()
	if err2 != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err2)
	}

	t.stdout, err2 = t.cmd.StdoutPipe()
	if err2 != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err2)
	}

	// Setup stderr if needed
	shouldPipeStderr := t.options != nil && (t.options.Stderr != nil || t.options.ExtraArgs["debug-to-stderr"] != nil)
	if shouldPipeStderr {
		t.stderr, err2 = t.cmd.StderrPipe()
		if err2 != nil {
			return fmt.Errorf("failed to create stderr pipe: %w", err2)
		}
	}

	// Start process
	if err := t.cmd.Start(); err != nil {
		if t.cwd != "" {
			if _, statErr := os.Stat(t.cwd); os.IsNotExist(statErr) {
				return fmt.Errorf("working directory does not exist: %s", t.cwd)
			}
		}
		return fmt.Errorf("failed to start Claude Code: %w", err)
	}

	t.ready = true

	// Start reading stdout
	t.wg.Add(1)
	go t.readMessages()

	// Start reading stderr if piped
	if shouldPipeStderr && t.stderr != nil {
		t.wg.Add(1)
		go t.handleStderr()
	}

	// Close stdin immediately for non-streaming mode
	if !t.isStreaming {
		t.stdin.Close()
	}

	return nil
}

// Version constant for SDK version.
// Note: This is duplicated from the main package to avoid circular imports.
const Version = "0.1.0"

// readMessages reads messages from stdout and sends them to the channel.
func (t *SubprocessCLITransport) readMessages() {
	defer t.wg.Done()
	defer close(t.messagesChan)

	scanner := bufio.NewScanner(t.stdout)
	scanner.Buffer(make([]byte, t.maxBufferSize), t.maxBufferSize)

	jsonBuffer := ""

	for scanner.Scan() {
		if t.closed.Load() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Accumulate partial JSON
		jsonBuffer += line

		if len(jsonBuffer) > t.maxBufferSize {
			jsonBuffer = ""
			continue
		}

		// Try to parse JSON
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(jsonBuffer), &data); err != nil {
			// Not complete JSON yet, continue accumulating
			continue
		}

		jsonBuffer = ""
		t.messagesChan <- data
	}

	// Wait for process to finish
	if t.cmd != nil {
		t.cmd.Wait()
	}
}

// handleStderr reads stderr and invokes callbacks.
func (t *SubprocessCLITransport) handleStderr() {
	defer t.wg.Done()

	if t.stderr == nil {
		return
	}

	scanner := bufio.NewScanner(t.stderr)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if t.options != nil && t.options.Stderr != nil {
			t.options.Stderr(line)
		}
	}
}

// Write sends raw data to the transport.
func (t *SubprocessCLITransport) Write(data string) error {
	t.writeMu.Lock()
	defer t.writeMu.Unlock()

	if !t.ready || t.stdin == nil {
		return fmt.Errorf("transport is not ready for writing")
	}

	if t.cmd != nil && t.cmd.ProcessState != nil && t.cmd.ProcessState.Exited() {
		return fmt.Errorf("cannot write to terminated process (exit code: %d)", t.cmd.ProcessState.ExitCode())
	}

	if t.exitError != nil {
		return fmt.Errorf("cannot write to process that exited with error: %w", t.exitError)
	}

	_, err := io.WriteString(t.stdin, data)
	if err != nil {
		t.ready = false
		t.exitError = fmt.Errorf("failed to write to process stdin: %w", err)
		return t.exitError
	}

	return nil
}

// ReadMessages returns a channel that receives parsed JSON messages.
func (t *SubprocessCLITransport) ReadMessages() <-chan map[string]interface{} {
	return t.messagesChan
}

// Close closes the transport and cleans up resources.
func (t *SubprocessCLITransport) Close() error {
	// Clean up temp files
	for _, f := range t.tempFiles {
		os.Remove(f)
	}
	t.tempFiles = nil

	if t.cmd == nil {
		t.ready = false
		return nil
	}

	t.closed.Store(true)

	// Close stdin
	t.writeMu.Lock()
	t.ready = false
	if t.stdin != nil {
		t.stdin.Close()
		t.stdin = nil
	}
	t.writeMu.Unlock()

	// Cancel context
	if t.cancel != nil {
		t.cancel()
	}

	// Wait for goroutines
	t.wg.Wait()

	// Terminate process if still running
	if t.cmd.Process != nil && t.cmd.ProcessState == nil {
		t.cmd.Process.Kill()
		t.cmd.Wait()
	}

	t.cmd = nil
	t.stdout = nil
	t.stderr = nil
	t.exitError = nil

	return nil
}

// IsReady returns true if transport is ready for communication.
func (t *SubprocessCLITransport) IsReady() bool {
	return t.ready
}

// EndInput ends the input stream (closes stdin).
func (t *SubprocessCLITransport) EndInput() error {
	t.writeMu.Lock()
	defer t.writeMu.Unlock()

	if t.stdin != nil {
		err := t.stdin.Close()
		t.stdin = nil
		return err
	}
	return nil
}

// checkClaudeVersion checks Claude Code version and warns if below minimum.
func (t *SubprocessCLITransport) checkClaudeVersion() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*1e9) // 2 seconds
	defer cancel()

	cmd := exec.CommandContext(ctx, t.cliPath, "-v")
	output, err := cmd.Output()
	if err != nil {
		return
	}

	versionStr := strings.TrimSpace(string(output))
	re := regexp.MustCompile(`^(\d+\.\d+\.\d+)`)
	match := re.FindStringSubmatch(versionStr)
	if len(match) < 2 {
		return
	}

	version := match[1]
	if compareVersions(version, minimumCLIVersion) < 0 {
		fmt.Fprintf(os.Stderr, "Warning: Claude Code version %s is unsupported in the Agent SDK. "+
			"Minimum required version is %s. Some features may not work correctly.\n",
			version, minimumCLIVersion)
	}
}

// compareVersions compares two semantic versions.
// Returns -1 if v1 < v2, 0 if v1 == v2, 1 if v1 > v2.
func compareVersions(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	for i := 0; i < 3; i++ {
		var n1, n2 int
		if i < len(parts1) {
			fmt.Sscanf(parts1[i], "%d", &n1)
		}
		if i < len(parts2) {
			fmt.Sscanf(parts2[i], "%d", &n2)
		}

		if n1 < n2 {
			return -1
		}
		if n1 > n2 {
			return 1
		}
	}
	return 0
}
