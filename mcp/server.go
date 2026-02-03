package mcp

import (
	"context"
	"fmt"
	"sort"
)

// SchemaType represents JSON Schema types for tool parameters.
type SchemaType string

const (
	TypeString  SchemaType = "string"
	TypeNumber  SchemaType = "number"
	TypeInteger SchemaType = "integer"
	TypeBoolean SchemaType = "boolean"
)

// ContentItem represents a content item in tool results.
type ContentItem struct {
	Type     string `json:"type"`               // "text" or "image"
	Text     string `json:"text,omitempty"`     // For text content
	Data     string `json:"data,omitempty"`     // For image content (base64)
	MimeType string `json:"mimeType,omitempty"` // For image content
}

// ToolResult represents the result of a tool execution.
type ToolResult struct {
	Content []ContentItem `json:"content"`
	IsError bool          `json:"is_error,omitempty"`
}

// ToolHandler is the function signature for tool handlers.
type ToolHandler func(ctx context.Context, args map[string]interface{}) (*ToolResult, error)

// SdkMcpTool represents an SDK MCP tool definition.
type SdkMcpTool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"input_schema"`
	Handler     ToolHandler `json:"-"`
}

// ToolInfo represents tool information for listing.
type ToolInfo struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

// SdkMcpServer represents an in-process MCP server.
type SdkMcpServer struct {
	name    string
	version string
	tools   map[string]*SdkMcpTool
}

// ListTools returns the list of available tools.
func (s *SdkMcpServer) ListTools() []ToolInfo {
	result := make([]ToolInfo, 0, len(s.tools))
	for _, tool := range s.tools {
		result = append(result, ToolInfo{
			Name:        tool.Name,
			Description: tool.Description,
			InputSchema: tool.InputSchema,
		})
	}
	// Sort by name for consistent ordering
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

// CallTool executes a tool by name with given arguments.
func (s *SdkMcpServer) CallTool(ctx context.Context, name string, args map[string]interface{}) (*ToolResult, error) {
	tool, ok := s.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool '%s' not found", name)
	}
	return tool.Handler(ctx, args)
}

// McpSdkServerConfig represents SDK MCP server configuration.
type McpSdkServerConfig struct {
	Type     string        `json:"type"` // Always "sdk"
	Name     string        `json:"name"`
	Instance *SdkMcpServer `json:"-"`
}

// NewTool creates a new SDK MCP tool with the given parameters.
// It converts simple type mappings to JSON Schema format.
func NewTool(name, description string, params map[string]SchemaType, handler ToolHandler) *SdkMcpTool {
	properties := make(map[string]interface{})
	required := make([]string, 0, len(params))

	for paramName, paramType := range params {
		properties[paramName] = map[string]interface{}{
			"type": string(paramType),
		}
		required = append(required, paramName)
	}

	// Sort required for consistent ordering
	sort.Strings(required)

	inputSchema := map[string]interface{}{
		"type":       "object",
		"properties": properties,
		"required":   required,
	}

	return &SdkMcpTool{
		Name:        name,
		Description: description,
		InputSchema: inputSchema,
		Handler:     handler,
	}
}

// CreateSdkMcpServer creates an in-process MCP server.
func CreateSdkMcpServer(name, version string, tools []*SdkMcpTool) *McpSdkServerConfig {
	toolMap := make(map[string]*SdkMcpTool)
	for _, tool := range tools {
		if tool != nil {
			toolMap[tool.Name] = tool
		}
	}

	server := &SdkMcpServer{
		name:    name,
		version: version,
		tools:   toolMap,
	}

	return &McpSdkServerConfig{
		Type:     "sdk",
		Name:     name,
		Instance: server,
	}
}
