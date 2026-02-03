package mcp

import (
	"context"
	"encoding/json"
	"testing"
)

// TestJSONRPCRequest tests JSON-RPC request structure.
func TestJSONRPCRequest(t *testing.T) {
	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/list",
		Params:  nil,
	}

	if req.JSONRPC != "2.0" {
		t.Errorf("expected JSONRPC '2.0', got '%s'", req.JSONRPC)
	}
	if req.Method != "tools/list" {
		t.Errorf("expected method 'tools/list', got '%s'", req.Method)
	}
}

// TestJSONRPCRequestWithParams tests JSON-RPC request with parameters.
func TestJSONRPCRequestWithParams(t *testing.T) {
	params := map[string]interface{}{
		"name":      "greet",
		"arguments": map[string]interface{}{"name": "World"},
	}
	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/call",
		Params:  params,
	}

	if req.Params == nil {
		t.Error("expected params to be set")
	}
	p := req.Params.(map[string]interface{})
	if p["name"] != "greet" {
		t.Errorf("expected name 'greet', got '%v'", p["name"])
	}
}

// TestJSONRPCResponse tests JSON-RPC response structure.
func TestJSONRPCResponse(t *testing.T) {
	resp := &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      1,
		Result: map[string]interface{}{
			"tools": []interface{}{},
		},
	}

	if resp.JSONRPC != "2.0" {
		t.Errorf("expected JSONRPC '2.0', got '%s'", resp.JSONRPC)
	}
	if resp.Error != nil {
		t.Error("expected no error")
	}
}

// TestJSONRPCError tests JSON-RPC error structure.
func TestJSONRPCError(t *testing.T) {
	resp := &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      1,
		Error: &JSONRPCError{
			Code:    -32601,
			Message: "Method not found",
		},
	}

	if resp.Error == nil {
		t.Fatal("expected error to be set")
	}
	if resp.Error.Code != -32601 {
		t.Errorf("expected code -32601, got %d", resp.Error.Code)
	}
	if resp.Error.Message != "Method not found" {
		t.Errorf("expected message 'Method not found', got '%s'", resp.Error.Message)
	}
}

// TestJSONRPCRequestSerialization tests JSON serialization of request.
func TestJSONRPCRequestSerialization(t *testing.T) {
	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/list",
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var parsed JSONRPCRequest
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if parsed.JSONRPC != "2.0" {
		t.Errorf("expected JSONRPC '2.0', got '%s'", parsed.JSONRPC)
	}
	if parsed.Method != "tools/list" {
		t.Errorf("expected method 'tools/list', got '%s'", parsed.Method)
	}
}

// TestMCPProtocolHandler tests the MCP protocol handler.
func TestMCPProtocolHandler(t *testing.T) {
	greetTool := NewTool("greet", "Greet a user", map[string]SchemaType{
		"name": TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		name := args["name"].(string)
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{greetTool})
	handler := NewProtocolHandler(server.Instance)

	if handler == nil {
		t.Fatal("expected handler to be created")
	}
}

// TestMCPProtocolHandlerInitialize tests the initialize method.
func TestMCPProtocolHandlerInitialize(t *testing.T) {
	server := CreateSdkMcpServer("test-server", "1.0.0", nil)
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
	}

	resp := handler.HandleRequest(context.Background(), req)

	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
	if resp.ID != 1 {
		t.Errorf("expected ID 1, got %v", resp.ID)
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be map")
	}
	if result["protocolVersion"] != MCPProtocolVersion {
		t.Errorf("expected protocol version '%s', got '%v'", MCPProtocolVersion, result["protocolVersion"])
	}
}

// TestMCPProtocolHandlerToolsList tests the tools/list method.
func TestMCPProtocolHandlerToolsList(t *testing.T) {
	greetTool := NewTool("greet", "Greet a user", map[string]SchemaType{
		"name": TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		return &ToolResult{Content: []ContentItem{{Type: "text", Text: "Hello"}}}, nil
	})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{greetTool})
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/list",
	}

	resp := handler.HandleRequest(context.Background(), req)

	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be map")
	}

	tools, ok := result["tools"].([]map[string]interface{})
	if !ok {
		t.Fatal("expected tools to be array")
	}
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(tools))
	}
	if tools[0]["name"] != "greet" {
		t.Errorf("expected tool name 'greet', got '%v'", tools[0]["name"])
	}
}

// TestMCPProtocolHandlerToolsCall tests the tools/call method.
func TestMCPProtocolHandlerToolsCall(t *testing.T) {
	greetTool := NewTool("greet", "Greet a user", map[string]SchemaType{
		"name": TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		name := args["name"].(string)
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{greetTool})
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      3,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      "greet",
			"arguments": map[string]interface{}{"name": "World"},
		},
	}

	resp := handler.HandleRequest(context.Background(), req)

	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be map")
	}

	content, ok := result["content"].([]map[string]interface{})
	if !ok {
		t.Fatal("expected content to be array")
	}
	if len(content) != 1 {
		t.Fatalf("expected 1 content item, got %d", len(content))
	}
	if content[0]["text"] != "Hello, World!" {
		t.Errorf("expected 'Hello, World!', got '%v'", content[0]["text"])
	}
}

// TestMCPProtocolHandlerToolsCallNotFound tests calling non-existent tool.
func TestMCPProtocolHandlerToolsCallNotFound(t *testing.T) {
	server := CreateSdkMcpServer("test-server", "1.0.0", nil)
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      4,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      "nonexistent",
			"arguments": map[string]interface{}{},
		},
	}

	resp := handler.HandleRequest(context.Background(), req)

	if resp.Error == nil {
		t.Fatal("expected error for non-existent tool")
	}
	if resp.Error.Code != JSONRPCInternalError {
		t.Errorf("expected code %d, got %d", JSONRPCInternalError, resp.Error.Code)
	}
}

// TestMCPProtocolHandlerMethodNotFound tests unknown method.
func TestMCPProtocolHandlerMethodNotFound(t *testing.T) {
	server := CreateSdkMcpServer("test-server", "1.0.0", nil)
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      5,
		Method:  "unknown/method",
	}

	resp := handler.HandleRequest(context.Background(), req)

	if resp.Error == nil {
		t.Fatal("expected error for unknown method")
	}
	if resp.Error.Code != JSONRPCMethodNotFound {
		t.Errorf("expected code %d, got %d", JSONRPCMethodNotFound, resp.Error.Code)
	}
}

// TestMCPProtocolHandlerNotificationsInitialized tests notifications/initialized.
func TestMCPProtocolHandlerNotificationsInitialized(t *testing.T) {
	server := CreateSdkMcpServer("test-server", "1.0.0", nil)
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      6,
		Method:  "notifications/initialized",
	}

	resp := handler.HandleRequest(context.Background(), req)

	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
	// notifications/initialized returns empty result
	if resp.Result == nil {
		t.Error("expected result to be set")
	}
}

// TestMCPProtocolHandlerToolsCallWithError tests tool returning error.
func TestMCPProtocolHandlerToolsCallWithError(t *testing.T) {
	errorTool := NewTool("error", "Returns error", map[string]SchemaType{},
		func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
			return &ToolResult{
				Content: []ContentItem{{Type: "text", Text: "Error occurred"}},
				IsError: true,
			}, nil
		})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{errorTool})
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      7,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      "error",
			"arguments": map[string]interface{}{},
		},
	}

	resp := handler.HandleRequest(context.Background(), req)

	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be map")
	}

	isError, ok := result["isError"].(bool)
	if !ok || !isError {
		t.Error("expected isError to be true")
	}
}

// TestMCPProtocolHandlerHandleRawMessage tests raw message handling.
func TestMCPProtocolHandlerHandleRawMessage(t *testing.T) {
	greetTool := NewTool("greet", "Greet a user", map[string]SchemaType{
		"name": TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		name := args["name"].(string)
		return &ToolResult{
			Content: []ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{greetTool})
	handler := NewProtocolHandler(server.Instance)

	// Test tools/call via raw message
	message := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name":      "greet",
			"arguments": map[string]interface{}{"name": "World"},
		},
	}

	resp := handler.HandleRawMessage(context.Background(), message)

	if resp["jsonrpc"] != "2.0" {
		t.Errorf("expected jsonrpc '2.0', got '%v'", resp["jsonrpc"])
	}
	if resp["id"] != 1 {
		t.Errorf("expected id 1, got '%v'", resp["id"])
	}
	if resp["error"] != nil {
		t.Fatalf("unexpected error: %v", resp["error"])
	}

	result, ok := resp["result"].(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be map")
	}

	content, ok := result["content"].([]map[string]interface{})
	if !ok {
		t.Fatal("expected content to be array")
	}
	if content[0]["text"] != "Hello, World!" {
		t.Errorf("expected 'Hello, World!', got '%v'", content[0]["text"])
	}
}

// TestMCPProtocolHandlerHandleRawMessageError tests raw message error handling.
func TestMCPProtocolHandlerHandleRawMessageError(t *testing.T) {
	server := CreateSdkMcpServer("test-server", "1.0.0", nil)
	handler := NewProtocolHandler(server.Instance)

	message := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "unknown/method",
	}

	resp := handler.HandleRawMessage(context.Background(), message)

	if resp["error"] == nil {
		t.Fatal("expected error")
	}

	errMap, ok := resp["error"].(map[string]interface{})
	if !ok {
		t.Fatal("expected error to be map")
	}
	if errMap["code"] != JSONRPCMethodNotFound {
		t.Errorf("expected code %d, got '%v'", JSONRPCMethodNotFound, errMap["code"])
	}
}

// TestJSONRPCErrorInterface tests JSONRPCError implements error interface.
func TestJSONRPCErrorInterface(t *testing.T) {
	err := &JSONRPCError{
		Code:    -32601,
		Message: "Method not found",
	}

	var e error = err
	if e.Error() != "JSON-RPC error -32601: Method not found" {
		t.Errorf("unexpected error message: %s", e.Error())
	}
}

// TestMCPProtocolHandlerInitializeServerInfo tests server info in initialize.
func TestMCPProtocolHandlerInitializeServerInfo(t *testing.T) {
	server := CreateSdkMcpServer("my-server", "2.0.0", nil)
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
	}

	resp := handler.HandleRequest(context.Background(), req)

	result := resp.Result.(map[string]interface{})
	serverInfo := result["serverInfo"].(map[string]interface{})

	if serverInfo["name"] != "my-server" {
		t.Errorf("expected name 'my-server', got '%v'", serverInfo["name"])
	}
	if serverInfo["version"] != "2.0.0" {
		t.Errorf("expected version '2.0.0', got '%v'", serverInfo["version"])
	}
}

// TestMCPProtocolHandlerToolsCallMissingName tests missing tool name.
func TestMCPProtocolHandlerToolsCallMissingName(t *testing.T) {
	server := CreateSdkMcpServer("test-server", "1.0.0", nil)
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"arguments": map[string]interface{}{},
		},
	}

	resp := handler.HandleRequest(context.Background(), req)

	if resp.Error == nil {
		t.Fatal("expected error for missing tool name")
	}
}

// TestMCPProtocolHandlerToolsCallInvalidParams tests invalid params.
func TestMCPProtocolHandlerToolsCallInvalidParams(t *testing.T) {
	server := CreateSdkMcpServer("test-server", "1.0.0", nil)
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params:  "invalid",
	}

	resp := handler.HandleRequest(context.Background(), req)

	if resp.Error == nil {
		t.Fatal("expected error for invalid params")
	}
}

// TestMCPProtocolHandlerToolsListMultiple tests listing multiple tools.
func TestMCPProtocolHandlerToolsListMultiple(t *testing.T) {
	tool1 := NewTool("add", "Add numbers", map[string]SchemaType{
		"a": TypeNumber,
		"b": TypeNumber,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		return &ToolResult{Content: []ContentItem{{Type: "text", Text: "OK"}}}, nil
	})

	tool2 := NewTool("greet", "Greet user", map[string]SchemaType{
		"name": TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		return &ToolResult{Content: []ContentItem{{Type: "text", Text: "OK"}}}, nil
	})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{tool1, tool2})
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/list",
	}

	resp := handler.HandleRequest(context.Background(), req)

	result := resp.Result.(map[string]interface{})
	tools := result["tools"].([]map[string]interface{})

	if len(tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(tools))
	}
}

// TestMCPProtocolHandlerToolsCallWithImageContent tests image content.
func TestMCPProtocolHandlerToolsCallWithImageContent(t *testing.T) {
	imageTool := NewTool("image", "Return image", map[string]SchemaType{},
		func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
			return &ToolResult{
				Content: []ContentItem{
					{Type: "image", Data: "base64data", MimeType: "image/png"},
				},
			}, nil
		})

	server := CreateSdkMcpServer("test-server", "1.0.0", []*SdkMcpTool{imageTool})
	handler := NewProtocolHandler(server.Instance)

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      "image",
			"arguments": map[string]interface{}{},
		},
	}

	resp := handler.HandleRequest(context.Background(), req)

	result := resp.Result.(map[string]interface{})
	content := result["content"].([]map[string]interface{})

	if content[0]["type"] != "image" {
		t.Errorf("expected type 'image', got '%v'", content[0]["type"])
	}
	if content[0]["data"] != "base64data" {
		t.Errorf("expected data 'base64data', got '%v'", content[0]["data"])
	}
	if content[0]["mimeType"] != "image/png" {
		t.Errorf("expected mimeType 'image/png', got '%v'", content[0]["mimeType"])
	}
}
