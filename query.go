package claude_agent_sdk

import (
	"context"

	"claude-agent-sdk-go-plus/internal"
	"claude-agent-sdk-go-plus/internal/pool"
	"claude-agent-sdk-go-plus/internal/transport"
	"claude-agent-sdk-go-plus/types"
)

// Query performs a one-shot query to Claude Code.
//
// This function is ideal for simple, stateless queries where you don't need
// bidirectional communication or conversation management. For interactive,
// stateful conversations, use ClaudeSDKClient instead.
//
// Parameters:
//   - ctx: Context for cancellation
//   - prompt: The prompt to send to Claude (string)
//   - options: Optional configuration (can be nil for defaults)
//
// Returns a channel that yields Message objects.
//
// Example:
//
//	for msg := range Query(ctx, "What is 2 + 2?", nil) {
//	    switch m := msg.(type) {
//	    case *types.AssistantMessage:
//	        for _, block := range m.Content {
//	            if tb, ok := block.(*types.TextBlock); ok {
//	                fmt.Println(tb.Text)
//	            }
//	        }
//	    case *types.ResultMessage:
//	        fmt.Printf("Cost: $%.4f\n", *m.TotalCostUSD)
//	    }
//	}
func Query(ctx context.Context, prompt string, options *types.ClaudeAgentOptions) <-chan types.Message {
	ch := make(chan types.Message, 100)

	// Use goroutine pool for better resource management
	err := pool.Submit(func() {
		defer close(ch)

		if options == nil {
			options = types.NewClaudeAgentOptions()
		}

		// Create transport with string prompt (non-streaming mode)
		// Environment variables are set via subprocess env, not os.Setenv
		t := transport.NewSubprocessCLITransport(prompt, options)

		// Connect transport
		if err := t.Connect(ctx); err != nil {
			// Send error as a result message
			ch <- &types.ResultMessage{
				Type:       "result",
				IsError:    true,
				ErrorType:  "connection_error",
				ErrorValue: err.Error(),
			}
			return
		}
		defer t.Close()

		// Create query handler (non-streaming mode)
		q := internal.NewQuery(t, false)

		// Start reading messages
		if err := q.Start(ctx); err != nil {
			ch <- &types.ResultMessage{
				Type:       "result",
				IsError:    true,
				ErrorType:  "start_error",
				ErrorValue: err.Error(),
			}
			return
		}
		defer q.Close()

		// Forward messages to output channel
		for msg := range q.ReceiveMessages() {
			select {
			case ch <- msg:
			case <-ctx.Done():
				return
			}
		}
	})

	if err != nil {
		// Pool submission failed, send error and close channel
		go func() {
			ch <- &types.ResultMessage{
				Type:       "result",
				IsError:    true,
				ErrorType:  "pool_error",
				ErrorValue: err.Error(),
			}
			close(ch)
		}()
	}

	return ch
}

// QueryWithStreaming performs a streaming query to Claude Code.
//
// This allows sending multiple messages through an input channel.
//
// Parameters:
//   - ctx: Context for cancellation
//   - inputChan: Channel for sending input messages
//   - options: Optional configuration (can be nil for defaults)
//
// Returns a channel that yields Message objects.
func QueryWithStreaming(ctx context.Context, inputChan <-chan map[string]interface{}, options *types.ClaudeAgentOptions) <-chan types.Message {
	ch := make(chan types.Message, 100)

	// Use goroutine pool for better resource management
	err := pool.Submit(func() {
		defer close(ch)

		if options == nil {
			options = types.NewClaudeAgentOptions()
		}

		// Create transport with channel prompt (streaming mode)
		// Environment variables are set via subprocess env, not os.Setenv
		t := transport.NewSubprocessCLITransport(inputChan, options)

		// Connect transport
		if err := t.Connect(ctx); err != nil {
			ch <- &types.ResultMessage{
				Type:       "result",
				IsError:    true,
				ErrorType:  "connection_error",
				ErrorValue: err.Error(),
			}
			return
		}
		defer t.Close()

		// Create query handler (streaming mode)
		q := internal.NewQuery(t, true)

		// Start reading messages
		if err := q.Start(ctx); err != nil {
			ch <- &types.ResultMessage{
				Type:       "result",
				IsError:    true,
				ErrorType:  "start_error",
				ErrorValue: err.Error(),
			}
			return
		}
		defer q.Close()

		// Initialize
		if _, err := q.Initialize(60e9); err != nil { // 60 seconds
			ch <- &types.ResultMessage{
				Type:       "result",
				IsError:    true,
				ErrorType:  "init_error",
				ErrorValue: err.Error(),
			}
			return
		}

		// Stream input in background using pool
		done := make(chan struct{})
		pool.Submit(func() {
			defer close(done)
			q.StreamInput(inputChan)
		})

		// Forward messages to output channel
		for msg := range q.ReceiveMessages() {
			select {
			case ch <- msg:
			case <-ctx.Done():
				return
			}
		}

		// Wait for input streaming to complete
		<-done
	})

	if err != nil {
		// Pool submission failed, send error and close channel
		go func() {
			ch <- &types.ResultMessage{
				Type:       "result",
				IsError:    true,
				ErrorType:  "pool_error",
				ErrorValue: err.Error(),
			}
			close(ch)
		}()
	}

	return ch
}
