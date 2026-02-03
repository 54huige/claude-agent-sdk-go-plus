package main

import (
	"context"
	"fmt"

	"claude-agent-sdk-go-plus/mcp"
)

// This example demonstrates how to create and use an SDK MCP Server.
// SDK MCP Servers run in-process, providing better performance than external servers.
// To run this example, rename the function to main() and comment out other main functions.
func ExampleMcpServer() {
	// Create tools using NewTool
	greetTool := mcp.NewTool(
		"greet",
		"Greet a user by name",
		map[string]mcp.SchemaType{
			"name": mcp.TypeString,
		},
		func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
			name := args["name"].(string)
			return &mcp.ToolResult{
				Content: []mcp.ContentItem{
					{Type: "text", Text: fmt.Sprintf("Hello, %s!", name)},
				},
			}, nil
		},
	)

	addTool := mcp.NewTool(
		"add",
		"Add two numbers together",
		map[string]mcp.SchemaType{
			"a": mcp.TypeNumber,
			"b": mcp.TypeNumber,
		},
		func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
			a := args["a"].(float64)
			b := args["b"].(float64)
			result := a + b
			return &mcp.ToolResult{
				Content: []mcp.ContentItem{
					{Type: "text", Text: fmt.Sprintf("%.2f + %.2f = %.2f", a, b, result)},
				},
			}, nil
		},
	)

	// Create the SDK MCP Server with the tools
	server := mcp.CreateSdkMcpServer(
		"calculator",
		"1.0.0",
		[]*mcp.SdkMcpTool{greetTool, addTool},
	)

	// List available tools
	fmt.Println("Available tools:")
	for _, tool := range server.Instance.ListTools() {
		fmt.Printf("  - %s: %s\n", tool.Name, tool.Description)
	}

	// Call a tool directly
	ctx := context.Background()
	result, err := server.Instance.CallTool(ctx, "greet", map[string]interface{}{
		"name": "World",
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("\nGreet result: %s\n", result.Content[0].Text)

	// Call the add tool
	result, err = server.Instance.CallTool(ctx, "add", map[string]interface{}{
		"a": 10.5,
		"b": 20.3,
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Add result: %s\n", result.Content[0].Text)

	// The server config can be used with ClaudeAgentOptions
	fmt.Printf("\nServer config type: %s, name: %s\n", server.Type, server.Name)
}
