package claude_agent_sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"claude-agent-sdk-go-plus/internal"
	"claude-agent-sdk-go-plus/internal/pool"
	"claude-agent-sdk-go-plus/internal/transport"
	"claude-agent-sdk-go-plus/types"
)

// ClaudeSDKClient provides bidirectional, interactive conversations with Claude Code.
//
// This client provides full control over the conversation flow with support
// for streaming, interrupts, and dynamic message sending. For simple one-shot
// queries, consider using the Query() function instead.
type ClaudeSDKClient struct {
	options   *types.ClaudeAgentOptions
	transport transport.Transport
	query     *internal.Query
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewClaudeSDKClient creates a new ClaudeSDKClient.
func NewClaudeSDKClient(options *types.ClaudeAgentOptions) *ClaudeSDKClient {
	if options == nil {
		options = types.NewClaudeAgentOptions()
	}
	return &ClaudeSDKClient{
		options: options,
	}
}

// Connect connects to Claude with an optional initial prompt.
// If prompt is nil, connects with an empty stream for interactive use.
func (c *ClaudeSDKClient) Connect(ctx context.Context, prompt interface{}) error {
	// Environment variables are set via subprocess env, not os.Setenv
	c.ctx, c.cancel = context.WithCancel(ctx)

	// Use empty channel if no prompt provided
	if prompt == nil {
		prompt = make(chan map[string]interface{})
	}

	// Create transport
	c.transport = transport.NewSubprocessCLITransport(prompt, c.options)

	// Connect transport
	if err := c.transport.Connect(c.ctx); err != nil {
		return err
	}

	// Create query handler
	_, isStreaming := prompt.(<-chan map[string]interface{})
	if _, ok := prompt.(chan map[string]interface{}); ok {
		isStreaming = true
	}
	c.query = internal.NewQuery(c.transport, isStreaming)

	// Start reading messages
	if err := c.query.Start(c.ctx); err != nil {
		return err
	}

	// Initialize if streaming
	if isStreaming {
		if _, err := c.query.Initialize(60 * time.Second); err != nil {
			return err
		}
	}

	return nil
}

// ReceiveMessages returns a channel for receiving all messages from Claude.
func (c *ClaudeSDKClient) ReceiveMessages() <-chan types.Message {
	if c.query == nil {
		ch := make(chan types.Message)
		close(ch)
		return ch
	}
	return c.query.ReceiveMessages()
}

// ReceiveResponse receives messages until and including a ResultMessage.
// This is a convenience method for single-response workflows.
func (c *ClaudeSDKClient) ReceiveResponse() <-chan types.Message {
	ch := make(chan types.Message, 100)

	// Use goroutine pool for better resource management
	pool.Submit(func() {
		defer close(ch)
		for msg := range c.ReceiveMessages() {
			ch <- msg
			if _, ok := msg.(*types.ResultMessage); ok {
				return
			}
		}
	})

	return ch
}

// Query sends a new request in streaming mode.
func (c *ClaudeSDKClient) Query(prompt string, sessionID string) error {
	if c.query == nil || c.transport == nil {
		return NewCLIConnectionError("not connected, call Connect() first", nil)
	}

	if sessionID == "" {
		sessionID = "default"
	}

	message := map[string]interface{}{
		"type": "user",
		"message": map[string]interface{}{
			"role":    "user",
			"content": prompt,
		},
		"parent_tool_use_id": nil,
		"session_id":         sessionID,
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal query message: %w", err)
	}
	return c.transport.Write(string(data) + "\n")
}

// Interrupt sends an interrupt signal.
func (c *ClaudeSDKClient) Interrupt() error {
	if c.query == nil {
		return NewCLIConnectionError("not connected, call Connect() first", nil)
	}
	return c.query.Interrupt()
}

// SetPermissionMode changes the permission mode during conversation.
func (c *ClaudeSDKClient) SetPermissionMode(mode string) error {
	if c.query == nil {
		return NewCLIConnectionError("not connected, call Connect() first", nil)
	}
	return c.query.SetPermissionMode(mode)
}

// SetModel changes the AI model during conversation.
func (c *ClaudeSDKClient) SetModel(model string) error {
	if c.query == nil {
		return NewCLIConnectionError("not connected, call Connect() first", nil)
	}
	return c.query.SetModel(model)
}

// GetMcpStatus gets current MCP server connection status.
func (c *ClaudeSDKClient) GetMcpStatus() (map[string]interface{}, error) {
	if c.query == nil {
		return nil, NewCLIConnectionError("not connected, call Connect() first", nil)
	}
	return c.query.GetMcpStatus()
}

// Disconnect disconnects from Claude.
func (c *ClaudeSDKClient) Disconnect() error {
	if c.cancel != nil {
		c.cancel()
	}

	if c.query != nil {
		err := c.query.Close()
		c.query = nil
		return err
	}

	c.transport = nil
	return nil
}

// Close is an alias for Disconnect.
func (c *ClaudeSDKClient) Close() error {
	return c.Disconnect()
}
