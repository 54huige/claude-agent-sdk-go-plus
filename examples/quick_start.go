// Example: Quick Start with Claude Agent SDK for Go
//
// This example demonstrates basic usage of the SDK.
package main

import (
	"context"
	"fmt"

	sdk "claude-agent-sdk-go-plus"
	"claude-agent-sdk-go-plus/types"
)

func main() {
	ctx := context.Background()

	// Initialize the goroutine pool (optional - auto-initialized on first use)
	if err := sdk.InitPool(1000); err != nil {
		fmt.Printf("Failed to initialize pool: %v\n", err)
		return
	}
	defer sdk.ReleasePool() // Clean up pool on exit

	// Example 1: Simple one-shot query
	fmt.Println("=== Example 1: Simple Query ===")
	simpleQuery(ctx)

	// Example 2: Query with options
	fmt.Println("\n=== Example 2: Query with Options ===")
	queryWithOptions(ctx)

	// Example 3: Interactive client
	fmt.Println("\n=== Example 3: Interactive Client ===")
	interactiveClient(ctx)

	// Show pool stats
	fmt.Printf("\nPool stats - Running: %d, Free: %d, Cap: %d\n",
		sdk.PoolRunning(), sdk.PoolFree(), sdk.PoolCap())
}

// simpleQuery demonstrates a basic one-shot query.
func simpleQuery(ctx context.Context) {
	for msg := range sdk.Query(ctx, "What is 2 + 2?", nil) {
		switch m := msg.(type) {
		case *types.AssistantMessage:
			for _, block := range m.Content {
				if tb, ok := block.(*types.TextBlock); ok {
					fmt.Printf("Claude: %s\n", tb.Text)
				}
			}
		case *types.ResultMessage:
			if m.TotalCostUSD != nil {
				fmt.Printf("Cost: $%.6f\n", *m.TotalCostUSD)
			}
			fmt.Printf("Session ID: %s\n", m.SessionID)
		}
	}
}

// queryWithOptions demonstrates using ClaudeAgentOptions.
func queryWithOptions(ctx context.Context) {
	options := &types.ClaudeAgentOptions{
		SystemPrompt: "You are a helpful assistant. Be concise.",
		MaxTurns:     intPtr(1),
	}

	for msg := range sdk.Query(ctx, "Tell me a short joke", options) {
		switch m := msg.(type) {
		case *types.AssistantMessage:
			for _, block := range m.Content {
				if tb, ok := block.(*types.TextBlock); ok {
					fmt.Printf("Claude: %s\n", tb.Text)
				}
			}
		case *types.ResultMessage:
			fmt.Printf("Turns: %d\n", m.NumTurns)
		}
	}
}

// interactiveClient demonstrates using ClaudeSDKClient for multi-turn conversations.
func interactiveClient(ctx context.Context) {
	client := sdk.NewClaudeSDKClient(nil)

	// Connect with empty stream for interactive use
	if err := client.Connect(ctx, nil); err != nil {
		fmt.Printf("Failed to connect: %v\n", err)
		return
	}
	defer client.Close()

	// First query
	if err := client.Query("Hello! What's your name?", ""); err != nil {
		fmt.Printf("Failed to send query: %v\n", err)
		return
	}

	// Receive response
	for msg := range client.ReceiveResponse() {
		switch m := msg.(type) {
		case *types.AssistantMessage:
			for _, block := range m.Content {
				if tb, ok := block.(*types.TextBlock); ok {
					fmt.Printf("Claude: %s\n", tb.Text)
				}
			}
		case *types.ResultMessage:
			fmt.Printf("Response complete. Session: %s\n", m.SessionID)
		}
	}
}

func intPtr(i int) *int {
	return &i
}
