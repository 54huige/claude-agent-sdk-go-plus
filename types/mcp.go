package types

// McpServerType defines the type of MCP server.
type McpServerType string

const (
	McpServerTypeStdio McpServerType = "stdio"
	McpServerTypeSSE   McpServerType = "sse"
	McpServerTypeHTTP  McpServerType = "http"
	McpServerTypeSDK   McpServerType = "sdk"
)

// McpStdioServerConfig represents MCP stdio server configuration.
type McpStdioServerConfig struct {
	Type    McpServerType     `json:"type,omitempty"` // Optional, defaults to "stdio"
	Command string            `json:"command"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// McpSSEServerConfig represents MCP SSE server configuration.
type McpSSEServerConfig struct {
	Type    McpServerType     `json:"type"` // Must be "sse"
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

// McpHTTPServerConfig represents MCP HTTP server configuration.
type McpHTTPServerConfig struct {
	Type    McpServerType     `json:"type"` // Must be "http"
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

// McpServerConfig is a union type for all MCP server configurations.
// Use one of: McpStdioServerConfig, McpSSEServerConfig, McpHTTPServerConfig, or mcp.McpSdkServerConfig
type McpServerConfig interface{}

// SdkPluginConfig represents SDK plugin configuration.
type SdkPluginConfig struct {
	Type string `json:"type"` // Currently only "local" is supported
	Path string `json:"path"`
}
