package mcp

import (
	"context"
	"fmt"
)

// MCPProtocolVersion is the MCP protocol version supported by this SDK.
const MCPProtocolVersion = "2024-11-05"

// JSON-RPC 2.0 error codes
const (
	JSONRPCParseError     = -32700
	JSONRPCInvalidRequest = -32600
	JSONRPCMethodNotFound = -32601
	JSONRPCInvalidParams  = -32602
	JSONRPCInternalError  = -32603
)

// JSONRPCRequest represents a JSON-RPC 2.0 request.
type JSONRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response.
type JSONRPCResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      interface{}   `json:"id,omitempty"`
	Result  interface{}   `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
}

// JSONRPCError represents a JSON-RPC 2.0 error.
type JSONRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Error implements the error interface.
func (e *JSONRPCError) Error() string {
	return fmt.Sprintf("JSON-RPC error %d: %s", e.Code, e.Message)
}

// ProtocolHandler handles MCP protocol messages.
type ProtocolHandler struct {
	server *SdkMcpServer
}

// NewProtocolHandler creates a new MCP protocol handler.
func NewProtocolHandler(server *SdkMcpServer) *ProtocolHandler {
	return &ProtocolHandler{server: server}
}

// HandleRequest processes a JSON-RPC request and returns a response.
func (h *ProtocolHandler) HandleRequest(ctx context.Context, req *JSONRPCRequest) *JSONRPCResponse {
	resp := &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
	}

	switch req.Method {
	case "initialize":
		resp.Result = h.handleInitialize()
	case "tools/list":
		resp.Result = h.handleToolsList()
	case "tools/call":
		result, err := h.handleToolsCall(ctx, req.Params)
		if err != nil {
			resp.Error = &JSONRPCError{
				Code:    JSONRPCInternalError,
				Message: err.Error(),
			}
		} else {
			resp.Result = result
		}
	case "notifications/initialized":
		resp.Result = map[string]interface{}{}
	default:
		resp.Error = &JSONRPCError{
			Code:    JSONRPCMethodNotFound,
			Message: fmt.Sprintf("Method '%s' not found", req.Method),
		}
	}

	return resp
}

// handleInitialize handles the initialize method.
func (h *ProtocolHandler) handleInitialize() map[string]interface{} {
	return map[string]interface{}{
		"protocolVersion": MCPProtocolVersion,
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{
				"listChanged": false,
			},
		},
		"serverInfo": map[string]interface{}{
			"name":    h.server.name,
			"version": h.server.version,
		},
	}
}

// handleToolsList handles the tools/list method.
func (h *ProtocolHandler) handleToolsList() map[string]interface{} {
	tools := h.server.ListTools()
	toolList := make([]map[string]interface{}, len(tools))

	for i, tool := range tools {
		toolList[i] = map[string]interface{}{
			"name":        tool.Name,
			"description": tool.Description,
			"inputSchema": tool.InputSchema,
		}
	}

	return map[string]interface{}{
		"tools": toolList,
	}
}

// handleToolsCall handles the tools/call method.
func (h *ProtocolHandler) handleToolsCall(ctx context.Context, params interface{}) (map[string]interface{}, error) {
	p, ok := params.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid params")
	}

	name, ok := p["name"].(string)
	if !ok {
		return nil, fmt.Errorf("missing tool name")
	}

	args, _ := p["arguments"].(map[string]interface{})
	if args == nil {
		args = make(map[string]interface{})
	}

	result, err := h.server.CallTool(ctx, name, args)
	if err != nil {
		return nil, err
	}

	content := make([]map[string]interface{}, len(result.Content))
	for i, item := range result.Content {
		content[i] = map[string]interface{}{
			"type": item.Type,
		}
		if item.Type == "text" {
			content[i]["text"] = item.Text
		} else if item.Type == "image" {
			content[i]["data"] = item.Data
			content[i]["mimeType"] = item.MimeType
		}
	}

	response := map[string]interface{}{
		"content": content,
	}

	if result.IsError {
		response["isError"] = true
	}

	return response, nil
}

// HandleRawMessage processes a raw JSON-RPC message and returns a raw response.
func (h *ProtocolHandler) HandleRawMessage(ctx context.Context, message map[string]interface{}) map[string]interface{} {
	req := &JSONRPCRequest{
		JSONRPC: "2.0",
	}

	if id, ok := message["id"]; ok {
		req.ID = id
	}
	if method, ok := message["method"].(string); ok {
		req.Method = method
	}
	if params, ok := message["params"]; ok {
		req.Params = params
	}

	resp := h.HandleRequest(ctx, req)

	result := map[string]interface{}{
		"jsonrpc": resp.JSONRPC,
	}

	if resp.ID != nil {
		result["id"] = resp.ID
	}
	if resp.Error != nil {
		result["error"] = map[string]interface{}{
			"code":    resp.Error.Code,
			"message": resp.Error.Message,
		}
		if resp.Error.Data != nil {
			result["error"].(map[string]interface{})["data"] = resp.Error.Data
		}
	} else {
		result["result"] = resp.Result
	}

	return result
}
