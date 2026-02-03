# Claude Agent SDK for Go

Go SDK for Claude Agent. This is a Go port of the official [Claude Agent SDK for Python](https://github.com/anthropics/claude-agent-sdk-python).

## Installation

```bash
go get github.com/54huige/claude-agent-sdk-go-plus
```

**Prerequisites:**

- Go 1.21+
- Claude Code CLI installed: `curl -fsSL https://claude.ai/install.sh | bash`

You can also specify a custom CLI path:
```go
options := &types.ClaudeAgentOptions{
    CLIPath: "/path/to/claude",
}
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"

    sdk "claude-agent-sdk-go-plus"
    "claude-agent-sdk-go-plus/types"
)

func main() {
    ctx := context.Background()

    for msg := range sdk.Query(ctx, "What is 2 + 2?", nil) {
        if m, ok := msg.(*types.AssistantMessage); ok {
            for _, block := range m.Content {
                if tb, ok := block.(*types.TextBlock); ok {
                    fmt.Println(tb.Text)
                }
            }
        }
    }
}
```

## Basic Usage: Query()

`Query()` is a function for querying Claude Code. It returns a channel of response messages.

```go
import (
    sdk "claude-agent-sdk-go-plus"
    "claude-agent-sdk-go-plus/types"
)

// Simple query
for msg := range sdk.Query(ctx, "Hello Claude", nil) {
    if m, ok := msg.(*types.AssistantMessage); ok {
        for _, block := range m.Content {
            if tb, ok := block.(*types.TextBlock); ok {
                fmt.Println(tb.Text)
            }
        }
    }
}

// With options
options := &types.ClaudeAgentOptions{
    SystemPrompt: "You are a helpful assistant",
    MaxTurns:     1,
}

for msg := range sdk.Query(ctx, "Tell me a joke", options) {
    fmt.Printf("%+v\n", msg)
}
```

## Using Tools

Claude can use tools to perform actions. You can control which tools are available:

```go
options := &types.ClaudeAgentOptions{
    AllowedTools: []string{"Read", "Write", "Edit"},  // Only allow specific tools
}

for msg := range sdk.Query(ctx, "Read the file main.go", options) {
    switch m := msg.(type) {
    case *types.AssistantMessage:
        for _, block := range m.Content {
            if tb, ok := block.(*types.ToolUseBlock); ok {
                fmt.Printf("Tool: %s\n", tb.Name)
            }
        }
    case *types.ResultMessage:
        fmt.Printf("Result: %s\n", m.Result)
    }
}
```

## Working Directory

Specify the working directory for Claude's operations:

```go
options := &types.ClaudeAgentOptions{
    Cwd: "/path/to/project",
}

for msg := range sdk.Query(ctx, "List all Go files", options) {
    // ...
}
```

## ClaudeSDKClient

For more control over the conversation, use `ClaudeSDKClient`:

```go
import (
    sdk "claude-agent-sdk-go-plus"
    "claude-agent-sdk-go-plus/types"
)

// Create a client
client := sdk.NewClaudeSDKClient(&types.ClaudeAgentOptions{
    SystemPrompt: "You are a code reviewer",
    MaxTurns:     10,
})

// Start a conversation
for msg := range client.Query(ctx, "Review this code for bugs") {
    // Handle messages
}

// Continue the conversation
for msg := range client.Query(ctx, "What about security issues?") {
    // Handle messages
}
```

## Custom Tools (SDK MCP Server)

Create custom tools using the SDK MCP Server:

```go
import (
    sdk "claude-agent-sdk-go-plus"
    "claude-agent-sdk-go-plus/mcp"
    "claude-agent-sdk-go-plus/types"
)

// Define a custom tool
weatherTool := mcp.NewTool(
    "get_weather",
    "Get the current weather for a location",
    map[string]mcp.SchemaType{
        "location": mcp.TypeString,
    },
    func(ctx context.Context, params map[string]interface{}) (*mcp.ToolResult, error) {
        location := params["location"].(string)
        // Your weather API logic here
        return &mcp.ToolResult{
            Content: []mcp.ContentItem{
                {Type: "text", Text: fmt.Sprintf("Weather in %s: Sunny, 25°C", location)},
            },
        }, nil
    },
)

// Create SDK MCP Server
server := mcp.CreateSdkMcpServer("weather-server", weatherTool)

// Use with Query
options := &types.ClaudeAgentOptions{
    McpServers: []types.McpServer{server},
}

for msg := range sdk.Query(ctx, "What's the weather in Tokyo?", options) {
    // Claude will use your custom tool
}
```

## Hooks

Hooks allow you to intercept and modify behavior at various points:

```go
options := &types.ClaudeAgentOptions{
    Hooks: &types.Hooks{
        PreToolCall: func(toolName string, params map[string]interface{}) error {
            fmt.Printf("About to call tool: %s\n", toolName)
            return nil // Return error to block the tool call
        },
        PostToolCall: func(toolName string, result interface{}) error {
            fmt.Printf("Tool %s completed\n", toolName)
            return nil
        },
    },
}
```

## Message Types

The SDK provides various message types:

```go
import "claude-agent-sdk-go-plus/types"

// Message types
types.AssistantMessage  // Claude's response
types.UserMessage       // User input
types.ResultMessage     // Final result
types.SystemMessage     // System messages

// Content block types
types.TextBlock         // Text content
types.ToolUseBlock      // Tool invocation
types.ToolResultBlock   // Tool result
```

## Error Handling

```go
for msg := range sdk.Query(ctx, "Do something", nil) {
    switch m := msg.(type) {
    case *types.AssistantMessage:
        // Handle assistant message
    case *types.ResultMessage:
        if m.IsError {
            fmt.Printf("Error: %s\n", m.Error)
        } else {
            fmt.Printf("Success: %s\n", m.Result)
        }
    case error:
        fmt.Printf("Stream error: %v\n", m)
    }
}
```

## Configuration Options

Full list of `ClaudeAgentOptions`:

```go
type ClaudeAgentOptions struct {
    // System prompt for Claude
    SystemPrompt string

    // Maximum conversation turns
    MaxTurns int

    // Working directory
    Cwd string

    // Custom CLI path
    CLIPath string

    // Allowed tools (empty = all tools)
    AllowedTools []string

    // Disallowed tools
    DisallowedTools []string

    // MCP servers
    McpServers []McpServer

    // Permission mode
    PermissionMode string

    // Hooks
    Hooks *Hooks
}
```

## Examples

See the [examples](./examples) directory for more examples:

- `basic_query.go` - Simple query example
- `with_tools.go` - Using tools
- `mcp_server_example.go` - Custom MCP server
- `client_example.go` - Using ClaudeSDKClient

## Development

### Running Tests

```bash
go test ./...
```

### Running Tests with Coverage

```bash
go test -cover ./...
```

### Building

```bash
go build ./...
```

## License

MIT License - see [LICENSE](./LICENSE) for details.
