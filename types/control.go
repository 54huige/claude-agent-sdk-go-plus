// Package types provides type definitions for Claude Agent SDK.
package types

// SDKControlInterruptRequest represents an interrupt control request.
type SDKControlInterruptRequest struct {
	Subtype string `json:"subtype"` // "interrupt"
}

// SDKControlPermissionRequest represents a tool permission control request.
type SDKControlPermissionRequest struct {
	Subtype               string                 `json:"subtype"` // "can_use_tool"
	ToolName              string                 `json:"tool_name"`
	Input                 map[string]interface{} `json:"input"`
	PermissionSuggestions []interface{}          `json:"permission_suggestions,omitempty"`
	BlockedPath           string                 `json:"blocked_path,omitempty"`
}

// SDKControlInitializeRequest represents an initialize control request.
type SDKControlInitializeRequest struct {
	Subtype string                      `json:"subtype"` // "initialize"
	Hooks   map[HookEvent]interface{}   `json:"hooks,omitempty"`
}

// SDKControlSetPermissionModeRequest represents a set permission mode request.
type SDKControlSetPermissionModeRequest struct {
	Subtype string `json:"subtype"` // "set_permission_mode"
	Mode    string `json:"mode"`
}

// SDKHookCallbackRequest represents a hook callback request.
type SDKHookCallbackRequest struct {
	Subtype    string      `json:"subtype"` // "hook_callback"
	CallbackID string      `json:"callback_id"`
	Input      interface{} `json:"input"`
	ToolUseID  string      `json:"tool_use_id,omitempty"`
}

// SDKControlMcpMessageRequest represents an MCP message request.
type SDKControlMcpMessageRequest struct {
	Subtype    string                 `json:"subtype"` // "mcp_message"
	ServerName string                 `json:"server_name"`
	Message    map[string]interface{} `json:"message"`
}

// SDKControlRewindFilesRequest represents a rewind files request.
type SDKControlRewindFilesRequest struct {
	Subtype       string `json:"subtype"` // "rewind_files"
	UserMessageID string `json:"user_message_id"`
}

// SDKControlSetModelRequest represents a set model request.
type SDKControlSetModelRequest struct {
	Subtype string  `json:"subtype"` // "set_model"
	Model   *string `json:"model,omitempty"`
}

// SDKControlMcpStatusRequest represents an MCP status request.
type SDKControlMcpStatusRequest struct {
	Subtype string `json:"subtype"` // "mcp_status"
}

// SDKControlRequestData is a union type for all control request data types.
type SDKControlRequestData interface{}

// SDKControlRequest represents a control request message.
type SDKControlRequest struct {
	Type      string                `json:"type"` // "control_request"
	RequestID string                `json:"request_id"`
	Request   SDKControlRequestData `json:"request"`
}

// ControlResponse represents a successful control response.
type ControlResponse struct {
	Subtype   string                 `json:"subtype"` // "success"
	RequestID string                 `json:"request_id"`
	Response  map[string]interface{} `json:"response,omitempty"`
}

// ControlErrorResponse represents an error control response.
type ControlErrorResponse struct {
	Subtype   string `json:"subtype"` // "error"
	RequestID string `json:"request_id"`
	Error     string `json:"error"`
}

// SDKControlResponseData is a union type for control response data.
type SDKControlResponseData interface{}

// SDKControlResponse represents a control response message.
type SDKControlResponse struct {
	Type     string                 `json:"type"` // "control_response"
	Response SDKControlResponseData `json:"response"`
}

// HookMatcherConfig represents the hook matcher configuration sent to CLI.
type HookMatcherConfig struct {
	Matcher         string   `json:"matcher,omitempty"`
	HookCallbackIDs []string `json:"hookCallbackIds"`
	Timeout         *float64 `json:"timeout,omitempty"`
}
