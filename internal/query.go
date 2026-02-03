// Package internal provides internal implementation details for Claude SDK.
package internal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"claude-agent-sdk-go-plus/internal/transport"
	"claude-agent-sdk-go-plus/mcp"
	"claude-agent-sdk-go-plus/types"
)

// Query handles message streaming on top of Transport.
type Query struct {
	transport     transport.Transport
	isStreaming   bool
	messagesChan  chan types.Message
	ctx           context.Context
	cancel        context.CancelFunc
	closed        atomic.Bool
	initialized   bool
	initResult    map[string]interface{}
	mu            sync.Mutex
	wg            sync.WaitGroup

	// Control protocol state
	pendingResponses map[string]chan map[string]interface{}
	pendingErrors    map[string]chan error
	requestCounter   int64

	// Hook callbacks
	hooks         map[types.HookEvent][]types.HookMatcher
	hookCallbacks map[string]types.HookCallback
	nextCallbackID int

	// Tool permission callback
	canUseTool types.CanUseTool

	// SDK MCP servers for in-process tool handling
	sdkMcpServers    map[string]*mcp.McpSdkServerConfig
	mcpHandlers      map[string]*mcp.ProtocolHandler

	// First result event for proper stream closure
	firstResultOnce sync.Once
	firstResultChan chan struct{}
}

// NewQuery creates a new Query instance.
func NewQuery(t transport.Transport, isStreaming bool) *Query {
	return &Query{
		transport:        t,
		isStreaming:      isStreaming,
		messagesChan:     make(chan types.Message, 100),
		pendingResponses: make(map[string]chan map[string]interface{}),
		pendingErrors:    make(map[string]chan error),
		hookCallbacks:    make(map[string]types.HookCallback),
		sdkMcpServers:    make(map[string]*mcp.McpSdkServerConfig),
		mcpHandlers:      make(map[string]*mcp.ProtocolHandler),
		firstResultChan:  make(chan struct{}),
	}
}

// NewQueryWithCallbacks creates a new Query instance with hook and permission callbacks.
func NewQueryWithCallbacks(
	t transport.Transport,
	isStreaming bool,
	hooks map[types.HookEvent][]types.HookMatcher,
	canUseTool types.CanUseTool,
) *Query {
	q := NewQuery(t, isStreaming)
	q.hooks = hooks
	q.canUseTool = canUseTool
	return q
}

// RegisterSdkMcpServer registers an SDK MCP server for in-process tool handling.
func (q *Query) RegisterSdkMcpServer(server *mcp.McpSdkServerConfig) {
	if server == nil || server.Instance == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.sdkMcpServers[server.Name] = server
	q.mcpHandlers[server.Name] = mcp.NewProtocolHandler(server.Instance)
}

// GetSdkMcpServers returns the registered SDK MCP servers.
func (q *Query) GetSdkMcpServers() map[string]*mcp.McpSdkServerConfig {
	q.mu.Lock()
	defer q.mu.Unlock()
	result := make(map[string]*mcp.McpSdkServerConfig)
	for k, v := range q.sdkMcpServers {
		result[k] = v
	}
	return result
}

// Start begins reading messages from transport.
func (q *Query) Start(ctx context.Context) error {
	q.ctx, q.cancel = context.WithCancel(ctx)

	q.wg.Add(1)
	go q.readMessages()

	return nil
}

// Initialize performs the initialization handshake if in streaming mode.
func (q *Query) Initialize(timeout time.Duration) (map[string]interface{}, error) {
	if !q.isStreaming {
		return nil, nil
	}

	// Build hooks configuration for initialization
	hooksConfig := q.buildHooksConfig()

	// Build initialize request
	request := map[string]interface{}{
		"subtype": "initialize",
		"hooks":   hooksConfig,
	}

	// Send control request and wait for response
	response, err := q.sendControlRequest(request, timeout)
	if err != nil {
		return nil, fmt.Errorf("initialize failed: %w", err)
	}

	q.initialized = true
	q.initResult = response
	return response, nil
}

// buildHooksConfig builds the hooks configuration for initialization.
func (q *Query) buildHooksConfig() map[string]interface{} {
	if q.hooks == nil || len(q.hooks) == 0 {
		return nil
	}

	hooksConfig := make(map[string]interface{})
	for event, matchers := range q.hooks {
		if len(matchers) == 0 {
			continue
		}

		matcherConfigs := make([]map[string]interface{}, 0, len(matchers))
		for _, matcher := range matchers {
			callbackIDs := make([]string, 0, len(matcher.Hooks))
			for _, callback := range matcher.Hooks {
				callbackID := fmt.Sprintf("hook_%d", q.nextCallbackID)
				q.nextCallbackID++
				q.hookCallbacks[callbackID] = callback
				callbackIDs = append(callbackIDs, callbackID)
			}

			matcherConfig := map[string]interface{}{
				"matcher":         matcher.Matcher,
				"hookCallbackIds": callbackIDs,
			}
			if matcher.Timeout > 0 {
				matcherConfig["timeout"] = matcher.Timeout
			}
			matcherConfigs = append(matcherConfigs, matcherConfig)
		}
		hooksConfig[string(event)] = matcherConfigs
	}

	if len(hooksConfig) == 0 {
		return nil
	}
	return hooksConfig
}

// generateRequestID generates a unique request ID.
func (q *Query) generateRequestID() string {
	counter := atomic.AddInt64(&q.requestCounter, 1)
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	return fmt.Sprintf("req_%d_%s", counter, hex.EncodeToString(randomBytes))
}

// sendControlRequest sends a control request and waits for response.
func (q *Query) sendControlRequest(request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	if !q.isStreaming {
		return nil, fmt.Errorf("control requests require streaming mode")
	}

	requestID := q.generateRequestID()

	// Create response channels
	responseChan := make(chan map[string]interface{}, 1)
	errorChan := make(chan error, 1)

	q.mu.Lock()
	q.pendingResponses[requestID] = responseChan
	q.pendingErrors[requestID] = errorChan
	q.mu.Unlock()

	defer func() {
		q.mu.Lock()
		delete(q.pendingResponses, requestID)
		delete(q.pendingErrors, requestID)
		q.mu.Unlock()
	}()

	// Build and send request
	controlRequest := map[string]interface{}{
		"type":       "control_request",
		"request_id": requestID,
		"request":    request,
	}

	data, err := json.Marshal(controlRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal control request: %w", err)
	}
	if err := q.transport.Write(string(data) + "\n"); err != nil {
		return nil, fmt.Errorf("failed to send control request: %w", err)
	}

	// Wait for response with timeout
	ctx := q.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	select {
	case response := <-responseChan:
		return response, nil
	case err := <-errorChan:
		return nil, err
	case <-time.After(timeout):
		return nil, fmt.Errorf("control request timeout: %v", request["subtype"])
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// readMessages reads messages from transport and routes them.
func (q *Query) readMessages() {
	defer q.wg.Done()
	defer close(q.messagesChan)

	for msg := range q.transport.ReadMessages() {
		if q.closed.Load() {
			break
		}

		msgType, _ := msg["type"].(string)

		// Handle control responses
		if msgType == "control_response" {
			q.handleControlResponse(msg)
			continue
		}

		// Handle incoming control requests from CLI
		if msgType == "control_request" {
			go q.handleControlRequest(msg)
			continue
		}

		// Track results for proper stream closure
		if msgType == "result" {
			q.firstResultOnce.Do(func() {
				close(q.firstResultChan)
			})
		}

		// Parse and send regular messages
		parsed, err := ParseMessage(msg)
		if err != nil {
			continue
		}

		select {
		case q.messagesChan <- parsed:
		case <-q.ctx.Done():
			return
		}
	}
}

// handleControlResponse handles control response messages.
func (q *Query) handleControlResponse(msg map[string]interface{}) {
	response, ok := msg["response"].(map[string]interface{})
	if !ok {
		return
	}

	requestID, _ := response["request_id"].(string)
	if requestID == "" {
		return
	}

	q.mu.Lock()
	responseChan, hasResponse := q.pendingResponses[requestID]
	errorChan, hasError := q.pendingErrors[requestID]
	q.mu.Unlock()

	subtype, _ := response["subtype"].(string)
	if subtype == "error" {
		errorMsg, _ := response["error"].(string)
		if hasError {
			errorChan <- fmt.Errorf("%s", errorMsg)
		}
		return
	}

	if hasResponse {
		responseData, _ := response["response"].(map[string]interface{})
		responseChan <- responseData
	}
}

// handleControlRequest handles incoming control requests from CLI.
func (q *Query) handleControlRequest(msg map[string]interface{}) {
	requestID, _ := msg["request_id"].(string)
	request, ok := msg["request"].(map[string]interface{})
	if !ok {
		q.sendControlError(requestID, "invalid request format")
		return
	}

	subtype, _ := request["subtype"].(string)

	var responseData map[string]interface{}
	var err error

	switch subtype {
	case "can_use_tool":
		responseData, err = q.handleCanUseTool(request)
	case "hook_callback":
		responseData, err = q.handleHookCallback(request)
	case "mcp_message":
		responseData, err = q.handleMcpMessage(request)
	default:
		err = fmt.Errorf("unsupported control request subtype: %s", subtype)
	}

	if err != nil {
		q.sendControlError(requestID, err.Error())
		return
	}

	q.sendControlSuccess(requestID, responseData)
}

// handleCanUseTool handles tool permission requests.
func (q *Query) handleCanUseTool(request map[string]interface{}) (map[string]interface{}, error) {
	if q.canUseTool == nil {
		return nil, fmt.Errorf("canUseTool callback is not provided")
	}

	toolName, _ := request["tool_name"].(string)
	input, _ := request["input"].(map[string]interface{})
	suggestions, _ := request["permission_suggestions"].([]interface{})

	// Build permission context
	permCtx := types.ToolPermissionContext{
		Signal:      nil,
		Suggestions: make([]types.PermissionUpdate, 0),
	}
	// Note: In full implementation, would parse suggestions into PermissionUpdate structs
	_ = suggestions

	// Call the permission callback
	ctx := q.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	result, err := q.canUseTool(ctx, toolName, input, permCtx)
	if err != nil {
		return nil, err
	}

	// Convert result to response format
	switch r := result.(type) {
	case types.PermissionResultAllow:
		responseData := map[string]interface{}{
			"behavior": "allow",
		}
		if r.UpdatedInput != nil {
			responseData["updatedInput"] = r.UpdatedInput
		} else {
			responseData["updatedInput"] = input
		}
		if r.UpdatedPermissions != nil {
			permissions := make([]map[string]interface{}, len(r.UpdatedPermissions))
			for i, p := range r.UpdatedPermissions {
				permissions[i] = p.ToDict()
			}
			responseData["updatedPermissions"] = permissions
		}
		return responseData, nil

	case types.PermissionResultDeny:
		responseData := map[string]interface{}{
			"behavior": "deny",
			"message":  r.Message,
		}
		if r.Interrupt {
			responseData["interrupt"] = true
		}
		return responseData, nil

	default:
		return nil, fmt.Errorf("invalid permission result type: %T", result)
	}
}

// handleHookCallback handles hook callback requests.
func (q *Query) handleHookCallback(request map[string]interface{}) (map[string]interface{}, error) {
	callbackID, _ := request["callback_id"].(string)
	callback, ok := q.hookCallbacks[callbackID]
	if !ok {
		return nil, fmt.Errorf("no hook callback found for ID: %s", callbackID)
	}

	input := request["input"]
	toolUseID, _ := request["tool_use_id"].(string)

	ctx := q.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	hookCtx := types.HookContext{
		Context: ctx,
		Signal:  nil,
	}

	output, err := callback(input, toolUseID, hookCtx)
	if err != nil {
		return nil, err
	}

	// Convert output to response format
	responseData, ok := output.(map[string]interface{})
	if !ok {
		// Try to convert structured output types
		switch o := output.(type) {
		case types.SyncHookJSONOutput:
			responseData = map[string]interface{}{}
			if o.Continue {
				responseData["continue"] = o.Continue
			}
			if o.SuppressOutput {
				responseData["suppressOutput"] = o.SuppressOutput
			}
			if o.StopReason != "" {
				responseData["stopReason"] = o.StopReason
			}
			if o.Decision != "" {
				responseData["decision"] = o.Decision
			}
			if o.SystemMessage != "" {
				responseData["systemMessage"] = o.SystemMessage
			}
			if o.Reason != "" {
				responseData["reason"] = o.Reason
			}
		case types.AsyncHookJSONOutput:
			responseData = map[string]interface{}{
				"async": o.Async,
			}
			if o.AsyncTimeout != nil {
				responseData["asyncTimeout"] = *o.AsyncTimeout
			}
		default:
			return nil, fmt.Errorf("invalid hook output type: %T", output)
		}
	}

	return responseData, nil
}

// handleMcpMessage handles MCP protocol messages from CLI.
func (q *Query) handleMcpMessage(request map[string]interface{}) (map[string]interface{}, error) {
	serverName, _ := request["server_name"].(string)
	message, ok := request["message"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid MCP message format")
	}

	q.mu.Lock()
	handler, exists := q.mcpHandlers[serverName]
	q.mu.Unlock()

	if !exists {
		return nil, fmt.Errorf("MCP server '%s' not found", serverName)
	}

	ctx := q.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	// Process the MCP message and return the response
	response := handler.HandleRawMessage(ctx, message)
	return map[string]interface{}{
		"message": response,
	}, nil
}

// sendControlSuccess sends a success control response.
func (q *Query) sendControlSuccess(requestID string, responseData map[string]interface{}) {
	response := map[string]interface{}{
		"type": "control_response",
		"response": map[string]interface{}{
			"subtype":    "success",
			"request_id": requestID,
			"response":   responseData,
		},
	}

	data, err := json.Marshal(response)
	if err != nil {
		return
	}
	q.transport.Write(string(data) + "\n")
}

// sendControlError sends an error control response.
func (q *Query) sendControlError(requestID string, errorMsg string) {
	response := map[string]interface{}{
		"type": "control_response",
		"response": map[string]interface{}{
			"subtype":    "error",
			"request_id": requestID,
			"error":      errorMsg,
		},
	}

	data, err := json.Marshal(response)
	if err != nil {
		return
	}
	q.transport.Write(string(data) + "\n")
}

// ReceiveMessages returns a channel for receiving parsed messages.
func (q *Query) ReceiveMessages() <-chan types.Message {
	return q.messagesChan
}

// StreamInput streams input messages to transport.
func (q *Query) StreamInput(inputChan <-chan map[string]interface{}) {
	for msg := range inputChan {
		if q.closed.Load() {
			break
		}
		data, err := json.Marshal(msg)
		if err != nil {
			continue
		}
		q.transport.Write(string(data) + "\n")
	}

	// End input after all messages sent
	q.transport.EndInput()
}

// Interrupt sends an interrupt control request.
func (q *Query) Interrupt() error {
	request := map[string]interface{}{
		"subtype": "interrupt",
	}

	_, err := q.sendControlRequest(request, 30*time.Second)
	return err
}

// SetPermissionMode changes the permission mode.
func (q *Query) SetPermissionMode(mode string) error {
	request := map[string]interface{}{
		"subtype": "set_permission_mode",
		"mode":    mode,
	}

	_, err := q.sendControlRequest(request, 30*time.Second)
	return err
}

// SetModel changes the AI model.
func (q *Query) SetModel(model string) error {
	request := map[string]interface{}{
		"subtype": "set_model",
		"model":   model,
	}

	_, err := q.sendControlRequest(request, 30*time.Second)
	return err
}

// GetMcpStatus gets current MCP server connection status.
func (q *Query) GetMcpStatus() (map[string]interface{}, error) {
	request := map[string]interface{}{
		"subtype": "mcp_status",
	}

	return q.sendControlRequest(request, 30*time.Second)
}

// RewindFiles rewinds tracked files to their state at a specific user message.
func (q *Query) RewindFiles(userMessageID string) error {
	request := map[string]interface{}{
		"subtype":         "rewind_files",
		"user_message_id": userMessageID,
	}

	_, err := q.sendControlRequest(request, 30*time.Second)
	return err
}

// Close closes the query and transport.
func (q *Query) Close() error {
	q.closed.Store(true)

	if q.cancel != nil {
		q.cancel()
	}

	q.wg.Wait()

	return q.transport.Close()
}
