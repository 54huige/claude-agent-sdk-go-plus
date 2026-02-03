package types

import (
	"testing"
)

// TestSDKControlInterruptRequest tests SDKControlInterruptRequest struct
func TestSDKControlInterruptRequest(t *testing.T) {
	req := SDKControlInterruptRequest{
		Subtype: "interrupt",
	}

	if req.Subtype != "interrupt" {
		t.Errorf("Subtype = %s, want interrupt", req.Subtype)
	}
}

// TestSDKControlPermissionRequest tests SDKControlPermissionRequest struct
func TestSDKControlPermissionRequest(t *testing.T) {
	req := SDKControlPermissionRequest{
		Subtype:               "can_use_tool",
		ToolName:              "Bash",
		Input:                 map[string]interface{}{"command": "ls"},
		PermissionSuggestions: []interface{}{},
		BlockedPath:           "/blocked/path",
	}

	if req.Subtype != "can_use_tool" {
		t.Errorf("Subtype = %s, want can_use_tool", req.Subtype)
	}
	if req.ToolName != "Bash" {
		t.Errorf("ToolName = %s, want Bash", req.ToolName)
	}
}

// TestSDKControlInitializeRequest tests SDKControlInitializeRequest struct
func TestSDKControlInitializeRequest(t *testing.T) {
	req := SDKControlInitializeRequest{
		Subtype: "initialize",
		Hooks: map[HookEvent]interface{}{
			HookEventPreToolUse: []interface{}{},
		},
	}

	if req.Subtype != "initialize" {
		t.Errorf("Subtype = %s, want initialize", req.Subtype)
	}
	if len(req.Hooks) != 1 {
		t.Errorf("Hooks length = %d, want 1", len(req.Hooks))
	}
}

// TestSDKControlSetPermissionModeRequest tests SDKControlSetPermissionModeRequest struct
func TestSDKControlSetPermissionModeRequest(t *testing.T) {
	req := SDKControlSetPermissionModeRequest{
		Subtype: "set_permission_mode",
		Mode:    string(PermissionModeBypassPermissions),
	}

	if req.Subtype != "set_permission_mode" {
		t.Errorf("Subtype = %s, want set_permission_mode", req.Subtype)
	}
	if req.Mode != "bypassPermissions" {
		t.Errorf("Mode = %s, want bypassPermissions", req.Mode)
	}
}

// TestSDKHookCallbackRequest tests SDKHookCallbackRequest struct
func TestSDKHookCallbackRequest(t *testing.T) {
	req := SDKHookCallbackRequest{
		Subtype:    "hook_callback",
		CallbackID: "hook_0",
		Input:      map[string]interface{}{"tool_name": "Bash"},
		ToolUseID:  "tool-use-123",
	}

	if req.Subtype != "hook_callback" {
		t.Errorf("Subtype = %s, want hook_callback", req.Subtype)
	}
	if req.CallbackID != "hook_0" {
		t.Errorf("CallbackID = %s, want hook_0", req.CallbackID)
	}
}

// TestSDKControlMcpMessageRequest tests SDKControlMcpMessageRequest struct
func TestSDKControlMcpMessageRequest(t *testing.T) {
	req := SDKControlMcpMessageRequest{
		Subtype:    "mcp_message",
		ServerName: "calculator",
		Message: map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "tools/list",
		},
	}

	if req.Subtype != "mcp_message" {
		t.Errorf("Subtype = %s, want mcp_message", req.Subtype)
	}
	if req.ServerName != "calculator" {
		t.Errorf("ServerName = %s, want calculator", req.ServerName)
	}
}

// TestSDKControlRewindFilesRequest tests SDKControlRewindFilesRequest struct
func TestSDKControlRewindFilesRequest(t *testing.T) {
	req := SDKControlRewindFilesRequest{
		Subtype:       "rewind_files",
		UserMessageID: "msg-123",
	}

	if req.Subtype != "rewind_files" {
		t.Errorf("Subtype = %s, want rewind_files", req.Subtype)
	}
	if req.UserMessageID != "msg-123" {
		t.Errorf("UserMessageID = %s, want msg-123", req.UserMessageID)
	}
}

// TestSDKControlRequest tests SDKControlRequest struct
func TestSDKControlRequest(t *testing.T) {
	req := SDKControlRequest{
		Type:      "control_request",
		RequestID: "req_1_abc123",
		Request: SDKControlInterruptRequest{
			Subtype: "interrupt",
		},
	}

	if req.Type != "control_request" {
		t.Errorf("Type = %s, want control_request", req.Type)
	}
	if req.RequestID != "req_1_abc123" {
		t.Errorf("RequestID = %s, want req_1_abc123", req.RequestID)
	}
}

// TestControlResponse tests ControlResponse struct
func TestControlResponse(t *testing.T) {
	resp := ControlResponse{
		Subtype:   "success",
		RequestID: "req_1_abc123",
		Response: map[string]interface{}{
			"behavior": "allow",
		},
	}

	if resp.Subtype != "success" {
		t.Errorf("Subtype = %s, want success", resp.Subtype)
	}
	if resp.RequestID != "req_1_abc123" {
		t.Errorf("RequestID = %s, want req_1_abc123", resp.RequestID)
	}
}

// TestControlErrorResponse tests ControlErrorResponse struct
func TestControlErrorResponse(t *testing.T) {
	resp := ControlErrorResponse{
		Subtype:   "error",
		RequestID: "req_1_abc123",
		Error:     "Something went wrong",
	}

	if resp.Subtype != "error" {
		t.Errorf("Subtype = %s, want error", resp.Subtype)
	}
	if resp.Error != "Something went wrong" {
		t.Errorf("Error = %s, want Something went wrong", resp.Error)
	}
}

// TestSDKControlResponse tests SDKControlResponse struct
func TestSDKControlResponse(t *testing.T) {
	resp := SDKControlResponse{
		Type: "control_response",
		Response: ControlResponse{
			Subtype:   "success",
			RequestID: "req_1_abc123",
			Response:  nil,
		},
	}

	if resp.Type != "control_response" {
		t.Errorf("Type = %s, want control_response", resp.Type)
	}
}
