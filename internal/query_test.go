package internal

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"claude-agent-sdk-go-plus/mcp"
	"claude-agent-sdk-go-plus/types"
)

// mockTransport implements transport.Transport for testing
type mockTransport struct {
	messages    chan map[string]interface{}
	writeData   []string
	ready       bool
	closed      bool
	endInputErr error
	writeErr    error
	connectErr  error
}

func newMockTransport() *mockTransport {
	return &mockTransport{
		messages: make(chan map[string]interface{}, 100),
		ready:    true,
	}
}

func (m *mockTransport) Connect(ctx context.Context) error {
	return m.connectErr
}

func (m *mockTransport) Write(data string) error {
	if m.writeErr != nil {
		return m.writeErr
	}
	m.writeData = append(m.writeData, data)
	return nil
}

func (m *mockTransport) ReadMessages() <-chan map[string]interface{} {
	return m.messages
}

func (m *mockTransport) Close() error {
	if !m.closed {
		m.closed = true
		close(m.messages)
	}
	return nil
}

func (m *mockTransport) IsReady() bool {
	return m.ready
}

func (m *mockTransport) EndInput() error {
	return m.endInputErr
}

// mockRespondingTransport is a mock transport that auto-responds to control requests
type mockRespondingTransport struct {
	*mockTransport
}

func newMockRespondingTransport() *mockRespondingTransport {
	return &mockRespondingTransport{
		mockTransport: newMockTransport(),
	}
}

func (m *mockRespondingTransport) Write(data string) error {
	if m.writeErr != nil {
		return m.writeErr
	}
	m.writeData = append(m.writeData, data)

	// Parse the request and send a response
	var request map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(data)), &request); err == nil {
		if request["type"] == "control_request" {
			requestID, _ := request["request_id"].(string)
			// Send success response
			go func() {
				time.Sleep(10 * time.Millisecond)
				m.messages <- map[string]interface{}{
					"type": "control_response",
					"response": map[string]interface{}{
						"subtype":    "success",
						"request_id": requestID,
						"response":   map[string]interface{}{},
					},
				}
			}()
		}
	}
	return nil
}

func TestNewQuery(t *testing.T) {
	tests := []struct {
		name        string
		isStreaming bool
	}{
		{"non-streaming query", false},
		{"streaming query", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := newMockTransport()
			q := NewQuery(transport, tt.isStreaming)

			if q == nil {
				t.Fatal("NewQuery returned nil")
			}
			if q.isStreaming != tt.isStreaming {
				t.Errorf("isStreaming = %v, want %v", q.isStreaming, tt.isStreaming)
			}
			if q.messagesChan == nil {
				t.Error("messagesChan should not be nil")
			}
		})
	}
}

func TestNewQueryWithCallbacks(t *testing.T) {
	transport := newMockTransport()
	hooks := map[types.HookEvent][]types.HookMatcher{
		types.HookEventPreToolUse: {{Matcher: "Bash", Timeout: 30.0}},
	}
	canUseTool := func(ctx context.Context, toolName string, input map[string]interface{}, permCtx types.ToolPermissionContext) (types.PermissionResult, error) {
		return types.PermissionResultAllow{Behavior: types.PermissionBehaviorAllow}, nil
	}

	q := NewQueryWithCallbacks(transport, true, hooks, canUseTool)

	if q == nil {
		t.Fatal("NewQueryWithCallbacks returned nil")
	}
	if q.hooks == nil {
		t.Error("hooks should not be nil")
	}
	if q.canUseTool == nil {
		t.Error("canUseTool should not be nil")
	}
}

func TestQuery_Start(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, false)

	ctx := context.Background()
	err := q.Start(ctx)

	if err != nil {
		t.Errorf("Start() error = %v", err)
	}

	transport.Close()
	time.Sleep(10 * time.Millisecond)
}

func TestQuery_Initialize_NonStreaming(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, false)

	result, err := q.Initialize(time.Second)

	if err != nil {
		t.Errorf("Initialize() error = %v", err)
	}
	if result != nil {
		t.Errorf("Initialize() for non-streaming should return nil, got %v", result)
	}
}

func TestQuery_Initialize_Streaming(t *testing.T) {
	transport := newMockRespondingTransport()
	q := NewQuery(transport, true)

	ctx := context.Background()
	q.Start(ctx)

	_, err := q.Initialize(time.Second)

	if err != nil {
		t.Errorf("Initialize() error = %v", err)
	}
	if len(transport.writeData) == 0 {
		t.Error("Initialize() should have written data to transport")
	}

	transport.Close()
}

func TestQuery_ReceiveMessages(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, false)

	ch := q.ReceiveMessages()
	if ch == nil {
		t.Error("ReceiveMessages() returned nil channel")
	}
}

func TestQuery_Interrupt(t *testing.T) {
	transport := newMockRespondingTransport()
	q := NewQuery(transport, true)

	ctx := context.Background()
	q.Start(ctx)

	err := q.Interrupt()

	if err != nil {
		t.Errorf("Interrupt() error = %v", err)
	}
	if len(transport.writeData) == 0 {
		t.Error("Interrupt() should have written data to transport")
	}

	transport.Close()
}

func TestQuery_SetPermissionMode(t *testing.T) {
	transport := newMockRespondingTransport()
	q := NewQuery(transport, true)

	ctx := context.Background()
	q.Start(ctx)

	err := q.SetPermissionMode("default")

	if err != nil {
		t.Errorf("SetPermissionMode() error = %v", err)
	}
	if len(transport.writeData) == 0 {
		t.Error("SetPermissionMode() should have written data to transport")
	}

	transport.Close()
}

func TestQuery_SetModel(t *testing.T) {
	transport := newMockRespondingTransport()
	q := NewQuery(transport, true)

	ctx := context.Background()
	q.Start(ctx)

	err := q.SetModel("claude-3-opus")

	if err != nil {
		t.Errorf("SetModel() error = %v", err)
	}
	if len(transport.writeData) == 0 {
		t.Error("SetModel() should have written data to transport")
	}

	transport.Close()
}

func TestQuery_GetMcpStatus(t *testing.T) {
	transport := newMockRespondingTransport()
	q := NewQuery(transport, true)

	ctx := context.Background()
	q.Start(ctx)

	_, err := q.GetMcpStatus()

	if err != nil {
		t.Errorf("GetMcpStatus() error = %v", err)
	}
	if len(transport.writeData) == 0 {
		t.Error("GetMcpStatus() should have written data to transport")
	}

	transport.Close()
}

func TestQuery_RewindFiles(t *testing.T) {
	transport := newMockRespondingTransport()
	q := NewQuery(transport, true)

	ctx := context.Background()
	q.Start(ctx)

	err := q.RewindFiles("msg-123")

	if err != nil {
		t.Errorf("RewindFiles() error = %v", err)
	}
	if len(transport.writeData) == 0 {
		t.Error("RewindFiles() should have written data to transport")
	}

	transport.Close()
}

func TestQuery_Close(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, false)

	err := q.Close()

	if err != nil {
		t.Errorf("Close() error = %v", err)
	}
	if !transport.closed {
		t.Error("Close() should have closed the transport")
	}
}

func TestQuery_ReadMessages_ParsesMessages(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, false)

	ctx := context.Background()
	q.Start(ctx)

	transport.messages <- map[string]interface{}{
		"type": "assistant",
		"message": map[string]interface{}{
			"role":    "assistant",
			"content": []interface{}{},
		},
	}

	transport.Close()

	var received []types.Message
	for msg := range q.ReceiveMessages() {
		received = append(received, msg)
	}

	if len(received) == 0 {
		t.Error("Should have received at least one message")
	}
}

func TestQuery_ReadMessages_SkipsControlResponses(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, false)

	ctx := context.Background()
	q.Start(ctx)

	transport.messages <- map[string]interface{}{
		"type": "control_response",
		"response": map[string]interface{}{
			"request_id": "test_1",
		},
	}
	transport.messages <- map[string]interface{}{
		"type": "assistant",
		"message": map[string]interface{}{
			"role":    "assistant",
			"content": []interface{}{},
		},
	}

	transport.Close()

	var received []types.Message
	for msg := range q.ReceiveMessages() {
		received = append(received, msg)
	}

	if len(received) != 1 {
		t.Errorf("Should have received 1 message, got %d", len(received))
	}
}

func TestQuery_StreamInput(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, true)

	inputChan := make(chan map[string]interface{}, 2)
	inputChan <- map[string]interface{}{"type": "user", "content": "hello"}
	inputChan <- map[string]interface{}{"type": "user", "content": "world"}
	close(inputChan)

	q.StreamInput(inputChan)

	if len(transport.writeData) != 2 {
		t.Errorf("StreamInput() should have written 2 messages, got %d", len(transport.writeData))
	}
}

func TestQuery_BuildHooksConfig(t *testing.T) {
	transport := newMockTransport()
	hooks := map[types.HookEvent][]types.HookMatcher{
		types.HookEventPreToolUse: {
			{
				Matcher: "Bash|Write",
				Hooks: []types.HookCallback{
					func(input types.HookInput, toolUseID string, ctx types.HookContext) (types.HookJSONOutput, error) {
						return types.SyncHookJSONOutput{Continue: true}, nil
					},
				},
				Timeout: 30.0,
			},
		},
	}

	q := NewQueryWithCallbacks(transport, true, hooks, nil)
	config := q.buildHooksConfig()

	if config == nil {
		t.Fatal("buildHooksConfig() returned nil")
	}

	preToolUse, ok := config["PreToolUse"].([]map[string]interface{})
	if !ok || len(preToolUse) == 0 {
		t.Error("PreToolUse hooks should be present")
	}

	if len(q.hookCallbacks) != 1 {
		t.Errorf("hookCallbacks should have 1 entry, got %d", len(q.hookCallbacks))
	}
}

func TestQuery_HandleControlResponse(t *testing.T) {
	transport := newMockRespondingTransport()
	q := NewQuery(transport, true)

	ctx := context.Background()
	q.Start(ctx)

	requestID := q.generateRequestID()
	responseChan := make(chan map[string]interface{}, 1)
	errorChan := make(chan error, 1)

	q.mu.Lock()
	q.pendingResponses[requestID] = responseChan
	q.pendingErrors[requestID] = errorChan
	q.mu.Unlock()

	transport.messages <- map[string]interface{}{
		"type": "control_response",
		"response": map[string]interface{}{
			"subtype":    "success",
			"request_id": requestID,
			"response":   map[string]interface{}{"status": "ok"},
		},
	}

	select {
	case resp := <-responseChan:
		if resp["status"] != "ok" {
			t.Errorf("Expected status ok, got %v", resp["status"])
		}
	case <-time.After(time.Second):
		t.Error("Timeout waiting for response")
	}

	transport.Close()
}

func TestQuery_HandleControlRequest_CanUseTool(t *testing.T) {
	transport := newMockTransport()
	canUseTool := func(ctx context.Context, toolName string, input map[string]interface{}, permCtx types.ToolPermissionContext) (types.PermissionResult, error) {
		if toolName == "Bash" {
			return types.PermissionResultAllow{Behavior: types.PermissionBehaviorAllow}, nil
		}
		return types.PermissionResultDeny{Behavior: types.PermissionBehaviorDeny, Message: "Not allowed"}, nil
	}

	q := NewQueryWithCallbacks(transport, true, nil, canUseTool)

	ctx := context.Background()
	q.Start(ctx)

	transport.messages <- map[string]interface{}{
		"type":       "control_request",
		"request_id": "test_1",
		"request": map[string]interface{}{
			"subtype":   "can_use_tool",
			"tool_name": "Bash",
			"input":     map[string]interface{}{"command": "ls"},
		},
	}

	time.Sleep(100 * time.Millisecond)

	if len(transport.writeData) == 0 {
		t.Error("Should have written a response")
	}

	var response map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(transport.writeData[0])), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response["type"] != "control_response" {
		t.Errorf("Expected control_response, got %v", response["type"])
	}

	transport.Close()
}

func TestQuery_HandleControlRequest_HookCallback(t *testing.T) {
	transport := newMockTransport()
	hooks := map[types.HookEvent][]types.HookMatcher{
		types.HookEventPreToolUse: {
			{
				Matcher: "Bash",
				Hooks: []types.HookCallback{
					func(input types.HookInput, toolUseID string, ctx types.HookContext) (types.HookJSONOutput, error) {
						return types.SyncHookJSONOutput{Continue: true, Reason: "Allowed"}, nil
					},
				},
			},
		},
	}

	q := NewQueryWithCallbacks(transport, true, hooks, nil)
	q.buildHooksConfig()

	ctx := context.Background()
	q.Start(ctx)

	transport.messages <- map[string]interface{}{
		"type":       "control_request",
		"request_id": "test_1",
		"request": map[string]interface{}{
			"subtype":     "hook_callback",
			"callback_id": "hook_0",
			"input":       map[string]interface{}{"tool_name": "Bash"},
		},
	}

	time.Sleep(100 * time.Millisecond)

	if len(transport.writeData) == 0 {
		t.Error("Should have written a response")
	}

	transport.Close()
}

func TestQuery_RegisterSdkMcpServer(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, true)

	greetTool := mcp.NewTool("greet", "Greet a user", map[string]mcp.SchemaType{
		"name": mcp.TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
		name := args["name"].(string)
		return &mcp.ToolResult{
			Content: []mcp.ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	})

	server := mcp.CreateSdkMcpServer("test-server", "1.0.0", []*mcp.SdkMcpTool{greetTool})
	q.RegisterSdkMcpServer(server)

	servers := q.GetSdkMcpServers()
	if len(servers) != 1 {
		t.Errorf("Expected 1 server, got %d", len(servers))
	}
	if servers["test-server"] == nil {
		t.Error("Expected test-server to be registered")
	}
}

func TestQuery_RegisterSdkMcpServer_Nil(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, true)

	q.RegisterSdkMcpServer(nil)

	servers := q.GetSdkMcpServers()
	if len(servers) != 0 {
		t.Errorf("Expected 0 servers, got %d", len(servers))
	}
}

func TestQuery_HandleControlRequest_McpMessage(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, true)

	greetTool := mcp.NewTool("greet", "Greet a user", map[string]mcp.SchemaType{
		"name": mcp.TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
		name := args["name"].(string)
		return &mcp.ToolResult{
			Content: []mcp.ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	})

	server := mcp.CreateSdkMcpServer("test-server", "1.0.0", []*mcp.SdkMcpTool{greetTool})
	q.RegisterSdkMcpServer(server)

	ctx := context.Background()
	q.Start(ctx)

	// Send MCP message request
	transport.messages <- map[string]interface{}{
		"type":       "control_request",
		"request_id": "test_mcp_1",
		"request": map[string]interface{}{
			"subtype":     "mcp_message",
			"server_name": "test-server",
			"message": map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      1,
				"method":  "tools/list",
			},
		},
	}

	time.Sleep(100 * time.Millisecond)

	if len(transport.writeData) == 0 {
		t.Error("Should have written a response")
	}

	var response map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(transport.writeData[0])), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response["type"] != "control_response" {
		t.Errorf("Expected control_response, got %v", response["type"])
	}

	respData := response["response"].(map[string]interface{})
	if respData["subtype"] != "success" {
		t.Errorf("Expected success, got %v", respData["subtype"])
	}

	transport.Close()
}

func TestQuery_HandleControlRequest_McpMessage_ToolsCall(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, true)

	greetTool := mcp.NewTool("greet", "Greet a user", map[string]mcp.SchemaType{
		"name": mcp.TypeString,
	}, func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
		name := args["name"].(string)
		return &mcp.ToolResult{
			Content: []mcp.ContentItem{{Type: "text", Text: "Hello, " + name + "!"}},
		}, nil
	})

	server := mcp.CreateSdkMcpServer("test-server", "1.0.0", []*mcp.SdkMcpTool{greetTool})
	q.RegisterSdkMcpServer(server)

	ctx := context.Background()
	q.Start(ctx)

	// Send MCP tools/call request
	transport.messages <- map[string]interface{}{
		"type":       "control_request",
		"request_id": "test_mcp_2",
		"request": map[string]interface{}{
			"subtype":     "mcp_message",
			"server_name": "test-server",
			"message": map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      2,
				"method":  "tools/call",
				"params": map[string]interface{}{
					"name":      "greet",
					"arguments": map[string]interface{}{"name": "World"},
				},
			},
		},
	}

	time.Sleep(100 * time.Millisecond)

	if len(transport.writeData) == 0 {
		t.Error("Should have written a response")
	}

	var response map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(transport.writeData[0])), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	respData := response["response"].(map[string]interface{})
	if respData["subtype"] != "success" {
		t.Errorf("Expected success, got %v", respData["subtype"])
	}

	// Check the MCP response contains the tool result
	respResponse := respData["response"].(map[string]interface{})
	mcpMessage := respResponse["message"].(map[string]interface{})
	result := mcpMessage["result"].(map[string]interface{})
	contentArr := result["content"].([]interface{})
	content := contentArr[0].(map[string]interface{})

	if content["text"] != "Hello, World!" {
		t.Errorf("Expected 'Hello, World!', got %v", content["text"])
	}

	transport.Close()
}

func TestQuery_HandleControlRequest_McpMessage_ServerNotFound(t *testing.T) {
	transport := newMockTransport()
	q := NewQuery(transport, true)

	ctx := context.Background()
	q.Start(ctx)

	// Send MCP message request for non-existent server
	transport.messages <- map[string]interface{}{
		"type":       "control_request",
		"request_id": "test_mcp_3",
		"request": map[string]interface{}{
			"subtype":     "mcp_message",
			"server_name": "nonexistent-server",
			"message": map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      1,
				"method":  "tools/list",
			},
		},
	}

	time.Sleep(100 * time.Millisecond)

	if len(transport.writeData) == 0 {
		t.Error("Should have written a response")
	}

	var response map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(transport.writeData[0])), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	respData := response["response"].(map[string]interface{})
	if respData["subtype"] != "error" {
		t.Errorf("Expected error, got %v", respData["subtype"])
	}

	transport.Close()
}
