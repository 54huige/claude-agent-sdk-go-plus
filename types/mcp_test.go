package types

import (
	"testing"
)

func TestMcpServerTypeConstants(t *testing.T) {
	tests := []struct {
		name       string
		serverType McpServerType
		value      string
	}{
		{"Stdio", McpServerTypeStdio, "stdio"},
		{"SSE", McpServerTypeSSE, "sse"},
		{"HTTP", McpServerTypeHTTP, "http"},
		{"SDK", McpServerTypeSDK, "sdk"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.serverType) != tt.value {
				t.Errorf("McpServerType%s = %q; want %q", tt.name, tt.serverType, tt.value)
			}
		})
	}
}

func TestMcpStdioServerConfig(t *testing.T) {
	tests := []struct {
		name   string
		config McpStdioServerConfig
	}{
		{
			name: "basic config",
			config: McpStdioServerConfig{
				Type:    McpServerTypeStdio,
				Command: "node",
				Args:    []string{"server.js"},
				Env:     map[string]string{"NODE_ENV": "production"},
			},
		},
		{
			name: "minimal config",
			config: McpStdioServerConfig{
				Type:    McpServerTypeStdio,
				Command: "python",
			},
		},
		{
			name: "with multiple args",
			config: McpStdioServerConfig{
				Type:    McpServerTypeStdio,
				Command: "npx",
				Args:    []string{"-y", "@modelcontextprotocol/server-filesystem", "/tmp"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.Type != McpServerTypeStdio {
				t.Errorf("McpStdioServerConfig.Type = %q; want %q", tt.config.Type, McpServerTypeStdio)
			}
			if tt.config.Command == "" {
				t.Error("McpStdioServerConfig.Command should not be empty")
			}
		})
	}
}

func TestMcpSSEServerConfig(t *testing.T) {
	tests := []struct {
		name   string
		config McpSSEServerConfig
	}{
		{
			name: "basic config",
			config: McpSSEServerConfig{
				Type:    McpServerTypeSSE,
				URL:     "http://localhost:3000/sse",
				Headers: map[string]string{"Authorization": "Bearer token"},
			},
		},
		{
			name: "minimal config",
			config: McpSSEServerConfig{
				Type: McpServerTypeSSE,
				URL:  "http://localhost:8080/events",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.Type != McpServerTypeSSE {
				t.Errorf("McpSSEServerConfig.Type = %q; want %q", tt.config.Type, McpServerTypeSSE)
			}
			if tt.config.URL == "" {
				t.Error("McpSSEServerConfig.URL should not be empty")
			}
		})
	}
}

func TestMcpHTTPServerConfig(t *testing.T) {
	tests := []struct {
		name   string
		config McpHTTPServerConfig
	}{
		{
			name: "basic config",
			config: McpHTTPServerConfig{
				Type:    McpServerTypeHTTP,
				URL:     "http://localhost:3000/api",
				Headers: map[string]string{"X-API-Key": "secret"},
			},
		},
		{
			name: "minimal config",
			config: McpHTTPServerConfig{
				Type: McpServerTypeHTTP,
				URL:  "http://localhost:8080/mcp",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.Type != McpServerTypeHTTP {
				t.Errorf("McpHTTPServerConfig.Type = %q; want %q", tt.config.Type, McpServerTypeHTTP)
			}
			if tt.config.URL == "" {
				t.Error("McpHTTPServerConfig.URL should not be empty")
			}
		})
	}
}

func TestSdkPluginConfig(t *testing.T) {
	tests := []struct {
		name   string
		config SdkPluginConfig
	}{
		{
			name: "local plugin",
			config: SdkPluginConfig{
				Type: "local",
				Path: "/path/to/plugin",
			},
		},
		{
			name: "remote plugin",
			config: SdkPluginConfig{
				Type: "remote",
				Path: "https://example.com/plugin",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.Type == "" {
				t.Error("SdkPluginConfig.Type should not be empty")
			}
			if tt.config.Path == "" {
				t.Error("SdkPluginConfig.Path should not be empty")
			}
		})
	}
}
