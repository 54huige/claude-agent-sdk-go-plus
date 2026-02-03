package mcp

import (
	"context"
	"testing"
)

// TestSdkMcpTool tests the SdkMcpTool struct creation and fields.
func TestSdkMcpTool(t *testing.T) {
	handler := func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Hello"}},
		}, nil
	}

	tool := &SdkMcpTool{
		Name:        "greet",
		Description: "Greet a user",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{"type": "string"},
			},
		},
		Handler: handler,
	}

	if tool.Name != "greet" {
		t.Errorf("expected name 'greet', got '%s'", tool.Name)
	}
	if tool.Description != "Greet a user" {
		t.Errorf("expected description 'Greet a user', got '%s'", tool.Description)
	}
	if tool.Handler == nil {
		t.Error("expected handler to be set")
	}
}

// TestNewTool tests the NewTool function for creating tools.
func TestNewTool(t *testing.T) {
	handler := func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		name := args["name"].(string)
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	}

	tool := NewTool("greet", "Greet a user", map[string]SchemaType{
		"name": TypeString,
	}, handler)

	if tool.Name != "greet" {
		t.Errorf("expected name 'greet', got '%s'", tool.Name)
	}
	if tool.Description != "Greet a user" {
		t.Errorf("expected description 'Greet a user', got '%s'", tool.Description)
	}

	// Verify input schema was converted to JSON Schema format
	schema, ok := tool.InputSchema.(map[string]interface{})
	if !ok {
		t.Fatal("expected InputSchema to be map[string]interface{}")
	}
	if schema["type"] != "object" {
		t.Errorf("expected schema type 'object', got '%v'", schema["type"])
	}
	props, ok := schema["properties"].(map[string]interface{})
	if !ok {
		t.Fatal("expected properties to be map[string]interface{}")
	}
	nameProp, ok := props["name"].(map[string]interface{})
	if !ok {
		t.Fatal("expected name property to be map[string]interface{}")
	}
	if nameProp["type"] != "string" {
		t.Errorf("expected name type 'string', got '%v'", nameProp["type"])
	}
}

// TestNewToolWithMultipleParams tests NewTool with multiple parameters.
func TestNewToolWithMultipleParams(t *testing.T) {
	handler := func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Result"}},
		}, nil
	}

	tool := NewTool("add", "Add two numbers", map[string]SchemaType{
		"a": TypeNumber,
		"b": TypeNumber,
	}, handler)

	schema := tool.InputSchema.(map[string]interface{})
	props := schema["properties"].(map[string]interface{})

	aProp := props["a"].(map[string]interface{})
	if aProp["type"] != "number" {
		t.Errorf("expected a type 'number', got '%v'", aProp["type"])
	}

	bProp := props["b"].(map[string]interface{})
	if bProp["type"] != "number" {
		t.Errorf("expected b type 'number', got '%v'", bProp["type"])
	}

	// Check required fields
	required := schema["required"].([]string)
	if len(required) != 2 {
		t.Errorf("expected 2 required fields, got %d", len(required))
	}
}

// TestNewToolWithAllTypes tests NewTool with all supported types.
func TestNewToolWithAllTypes(t *testing.T) {
	handler := func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		return &ToolResult{Content: []ContentItem{{Type: "text", Text: "OK"}}}, nil
	}

	tool := NewTool("test", "Test all types", map[string]SchemaType{
		"str":  TypeString,
		"num":  TypeNumber,
		"int":  TypeInteger,
		"bool": TypeBoolean,
	}, handler)

	schema := tool.InputSchema.(map[string]interface{})
	props := schema["properties"].(map[string]interface{})

	tests := []struct {
		name     string
		expected string
	}{
		{"str", "string"},
		{"num", "number"},
		{"int", "integer"},
		{"bool", "boolean"},
	}

	for _, tt := range tests {
		prop := props[tt.name].(map[string]interface{})
		if prop["type"] != tt.expected {
			t.Errorf("expected %s type '%s', got '%v'", tt.name, tt.expected, prop["type"])
		}
	}
}

// TestToolHandler tests that tool handler can be called correctly.
func TestToolHandler(t *testing.T) {
	handler := func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		name := args["name"].(string)
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	}

	tool := NewTool("greet", "Greet a user", map[string]SchemaType{
		"name": TypeString,
	}, handler)

	result, err := tool.Handler(context.Background(), map[string]interface{}{"name": "World"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Content) != 1 {
		t.Fatalf("expected 1 content item, got %d", len(result.Content))
	}
	if result.Content[0].Text != "Hello, World!" {
		t.Errorf("expected 'Hello, World!', got '%s'", result.Content[0].Text)
	}
}

// TestToolResultWithError tests ToolResult with IsError flag.
func TestToolResultWithError(t *testing.T) {
	handler := func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Error: Division by zero"}},
			IsError: true,
		}, nil
	}

	tool := NewTool("divide", "Divide numbers", map[string]SchemaType{
		"a": TypeNumber,
		"b": TypeNumber,
	}, handler)

	result, err := tool.Handler(context.Background(), map[string]interface{}{"a": 1.0, "b": 0.0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected IsError to be true")
	}
}

// TestCreateSdkMcpServer tests creating an SDK MCP server.
func TestCreateSdkMcpServer(t *testing.T) {
	greetTool := NewTool("greet", "Greet a user", map[string]SchemaType{
		"name": TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		name := args["name"].(string)
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{greetTool})

	if server.Type != "sdk" {
		t.Errorf("expected type 'sdk', got '%s'", server.Type)
	}
	if server.Name != "test-server" {
		t.Errorf("expected name 'test-server', got '%s'", server.Name)
	}
	if server.Instance == nil {
		t.Error("expected Instance to be set")
	}
}

// TestCreateSdkMcpServerWithMultipleTools tests server with multiple tools.
func TestCreateSdkMcpServerWithMultipleTools(t *testing.T) {
	addTool := NewTool("add", "Add numbers", map[string]SchemaType{
		"a": TypeNumber,
		"b": TypeNumber,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		a := args["a"].(float64)
		b := args["b"].(float64)
		_ = a + b
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Result"}},
		}, nil
	})

	multiplyTool := NewTool("multiply", "Multiply numbers", map[string]SchemaType{
		"a": TypeNumber,
		"b": TypeNumber,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Result"}},
		}, nil
	})

	server := CreateSdkMcpServer("calculator", "2.0.0", []*SdkMcpTool{addTool, multiplyTool})

	if server.Name != "calculator" {
		t.Errorf("expected name 'calculator', got '%s'", server.Name)
	}
}

// TestCreateSdkMcpServerWithNoTools tests server with no tools.
func TestCreateSdkMcpServerWithNoTools(t *testing.T) {
	server := CreateSdkMcpServer("empty-server", "1.0.0", nil)

	if server.Type != "sdk" {
		t.Errorf("expected type 'sdk', got '%s'", server.Type)
	}
	if server.Name != "empty-server" {
		t.Errorf("expected name 'empty-server', got '%s'", server.Name)
	}
}

// TestSdkMcpServerListTools tests listing tools from server.
func TestSdkMcpServerListTools(t *testing.T) {
	greetTool := NewTool("greet", "Greet a user", map[string]SchemaType{
		"name": TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		return &ToolResult{Content: []ContentItem{{Type: "text", Text: "Hello"}}}, nil
	})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{greetTool})

	tools := server.Instance.ListTools()
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(tools))
	}
	if tools[0].Name != "greet" {
		t.Errorf("expected tool name 'greet', got '%s'", tools[0].Name)
	}
	if tools[0].Description != "Greet a user" {
		t.Errorf("expected description 'Greet a user', got '%s'", tools[0].Description)
	}
}

// TestSdkMcpServerCallTool tests calling a tool from server.
func TestSdkMcpServerCallTool(t *testing.T) {
	greetTool := NewTool("greet", "Greet a user", map[string]SchemaType{
		"name": TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		name := args["name"].(string)
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{greetTool})

	result, err := server.Instance.CallTool(context.Background(), "greet", map[string]interface{}{"name": "World"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Content) != 1 {
		t.Fatalf("expected 1 content item, got %d", len(result.Content))
	}
	if result.Content[0].Text != "Hello, World!" {
		t.Errorf("expected 'Hello, World!', got '%s'", result.Content[0].Text)
	}
}

// TestSdkMcpServerCallToolNotFound tests calling a non-existent tool.
func TestSdkMcpServerCallToolNotFound(t *testing.T) {
	server := CreateSdkMcpServer("test-server", "1.0.0", nil)

	_, err := server.Instance.CallTool(context.Background(), "nonexistent", nil)
	if err == nil {
		t.Error("expected error for non-existent tool")
	}
}

// TestContentItemTypes tests different content item types.
func TestContentItemTypes(t *testing.T) {
	textItem := ContentItem{Type: "text", Text: "Hello"}
	if textItem.Type != "text" {
		t.Errorf("expected type 'text', got '%s'", textItem.Type)
	}

	imageItem := ContentItem{Type: "image", Data: "base64data", MimeType: "image/png"}
	if imageItem.Type != "image" {
		t.Errorf("expected type 'image', got '%s'", imageItem.Type)
	}
	if imageItem.MimeType != "image/png" {
		t.Errorf("expected mimeType 'image/png', got '%s'", imageItem.MimeType)
	}
}