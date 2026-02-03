package internal

import (
	"fmt"

	"claude-agent-sdk-go-plus/types"
)

// ParseMessage parses a raw message into a typed Message.
func ParseMessage(data map[string]interface{}) (types.Message, error) {
	msgType, ok := data["type"].(string)
	if !ok {
		return nil, fmt.Errorf("message missing 'type' field")
	}

	switch msgType {
	case "user":
		return parseUserMessage(data)
	case "assistant":
		return parseAssistantMessage(data)
	case "system":
		return parseSystemMessage(data)
	case "result":
		return parseResultMessage(data)
	case "stream_event":
		return parseStreamEvent(data)
	default:
		return nil, fmt.Errorf("unknown message type: %s", msgType)
	}
}

func parseUserMessage(data map[string]interface{}) (*types.UserMessage, error) {
	msg := &types.UserMessage{Type: "user"}

	if uuid, ok := data["uuid"].(string); ok {
		msg.UUID = uuid
	}

	if parentID, ok := data["parent_tool_use_id"].(string); ok {
		msg.ParentToolUseID = parentID
	}

	if result, ok := data["tool_use_result"].(map[string]interface{}); ok {
		msg.ToolUseResult = result
	}

	// Parse message content
	if message, ok := data["message"].(map[string]interface{}); ok {
		if content, ok := message["content"]; ok {
			msg.Content = content
		}
	}

	return msg, nil
}

func parseAssistantMessage(data map[string]interface{}) (*types.AssistantMessage, error) {
	msg := &types.AssistantMessage{Type: "assistant"}

	if parentID, ok := data["parent_tool_use_id"].(string); ok {
		msg.ParentToolUseID = parentID
	}

	// Parse message
	if message, ok := data["message"].(map[string]interface{}); ok {
		if model, ok := message["model"].(string); ok {
			msg.Model = model
		}

		if errStr, ok := message["error"].(string); ok {
			msg.Error = types.AssistantMessageError(errStr)
		}

		// Parse content blocks
		if contentList, ok := message["content"].([]interface{}); ok {
			msg.Content = parseContentBlocks(contentList)
		}
	}

	return msg, nil
}

func parseContentBlocks(contentList []interface{}) []types.ContentBlock {
	var blocks []types.ContentBlock

	for _, item := range contentList {
		block, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		blockType, _ := block["type"].(string)

		switch blockType {
		case "text":
			text, _ := block["text"].(string)
			blocks = append(blocks, types.NewTextBlock(text))

		case "thinking":
			thinking, _ := block["thinking"].(string)
			signature, _ := block["signature"].(string)
			blocks = append(blocks, types.NewThinkingBlock(thinking, signature))

		case "tool_use":
			id, _ := block["id"].(string)
			name, _ := block["name"].(string)
			input, _ := block["input"].(map[string]interface{})
			blocks = append(blocks, types.NewToolUseBlock(id, name, input))

		case "tool_result":
			toolUseID, _ := block["tool_use_id"].(string)
			content := block["content"]
			var isError *bool
			if e, ok := block["is_error"].(bool); ok {
				isError = &e
			}
			blocks = append(blocks, types.NewToolResultBlock(toolUseID, content, isError))
		}
	}

	return blocks
}

func parseSystemMessage(data map[string]interface{}) (*types.SystemMessage, error) {
	msg := &types.SystemMessage{
		Type: "system",
		Data: data,
	}

	if subtype, ok := data["subtype"].(string); ok {
		msg.Subtype = subtype
	}

	return msg, nil
}

func parseResultMessage(data map[string]interface{}) (*types.ResultMessage, error) {
	msg := &types.ResultMessage{Type: "result"}

	if subtype, ok := data["subtype"].(string); ok {
		msg.Subtype = subtype
	}

	if durationMs, ok := data["duration_ms"].(float64); ok {
		msg.DurationMs = int(durationMs)
	}

	if durationAPIMs, ok := data["duration_api_ms"].(float64); ok {
		msg.DurationAPIMs = int(durationAPIMs)
	}

	if isError, ok := data["is_error"].(bool); ok {
		msg.IsError = isError
	}

	if numTurns, ok := data["num_turns"].(float64); ok {
		msg.NumTurns = int(numTurns)
	}

	if sessionID, ok := data["session_id"].(string); ok {
		msg.SessionID = sessionID
	}

	if totalCost, ok := data["total_cost_usd"].(float64); ok {
		msg.TotalCostUSD = &totalCost
	}

	if usage, ok := data["usage"].(map[string]interface{}); ok {
		msg.Usage = usage
	}

	if result, ok := data["result"].(string); ok {
		msg.Result = result
	}

	if structuredOutput, ok := data["structured_output"]; ok {
		msg.StructuredOutput = structuredOutput
	}

	return msg, nil
}

func parseStreamEvent(data map[string]interface{}) (*types.StreamEvent, error) {
	msg := &types.StreamEvent{Type: "stream_event"}

	if uuid, ok := data["uuid"].(string); ok {
		msg.UUID = uuid
	}

	if sessionID, ok := data["session_id"].(string); ok {
		msg.SessionID = sessionID
	}

	if event, ok := data["event"].(map[string]interface{}); ok {
		msg.Event = event
	}

	if parentID, ok := data["parent_tool_use_id"].(string); ok {
		msg.ParentToolUseID = parentID
	}

	return msg, nil
}
