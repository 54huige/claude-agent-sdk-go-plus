// Package types provides type definitions for Claude Agent SDK.
package types

import "context"

// PermissionBehavior defines the permission behavior for tool execution.
type PermissionBehavior string

const (
	PermissionBehaviorAllow PermissionBehavior = "allow"
	PermissionBehaviorDeny  PermissionBehavior = "deny"
	PermissionBehaviorAsk   PermissionBehavior = "ask"
)

// PermissionUpdateDestination defines where permission updates are stored.
type PermissionUpdateDestination string

const (
	PermissionDestinationUserSettings    PermissionUpdateDestination = "userSettings"
	PermissionDestinationProjectSettings PermissionUpdateDestination = "projectSettings"
	PermissionDestinationLocalSettings   PermissionUpdateDestination = "localSettings"
	PermissionDestinationSession         PermissionUpdateDestination = "session"
)

// PermissionUpdateType defines the type of permission update.
type PermissionUpdateType string

const (
	PermissionUpdateTypeAddRules          PermissionUpdateType = "addRules"
	PermissionUpdateTypeReplaceRules      PermissionUpdateType = "replaceRules"
	PermissionUpdateTypeRemoveRules       PermissionUpdateType = "removeRules"
	PermissionUpdateTypeSetMode           PermissionUpdateType = "setMode"
	PermissionUpdateTypeAddDirectories    PermissionUpdateType = "addDirectories"
	PermissionUpdateTypeRemoveDirectories PermissionUpdateType = "removeDirectories"
)

// PermissionRuleValue represents a permission rule value.
type PermissionRuleValue struct {
	ToolName    string `json:"tool_name"`
	RuleContent string `json:"rule_content,omitempty"`
}

// PermissionUpdate represents a permission update configuration.
type PermissionUpdate struct {
	Type        PermissionUpdateType        `json:"type"`
	Rules       []PermissionRuleValue       `json:"rules,omitempty"`
	Behavior    PermissionBehavior          `json:"behavior,omitempty"`
	Mode        PermissionMode              `json:"mode,omitempty"`
	Directories []string                    `json:"directories,omitempty"`
	Destination PermissionUpdateDestination `json:"destination,omitempty"`
}

// ToDict converts PermissionUpdate to dictionary format matching TypeScript control protocol.
func (p *PermissionUpdate) ToDict() map[string]interface{} {
	result := map[string]interface{}{
		"type": string(p.Type),
	}

	// Add destination for all variants
	if p.Destination != "" {
		result["destination"] = string(p.Destination)
	}

	// Handle different type variants
	switch p.Type {
	case PermissionUpdateTypeAddRules, PermissionUpdateTypeReplaceRules, PermissionUpdateTypeRemoveRules:
		// Rules-based variants require rules and behavior
		if len(p.Rules) > 0 {
			rules := make([]map[string]interface{}, len(p.Rules))
			for i, rule := range p.Rules {
				rules[i] = map[string]interface{}{
					"toolName":    rule.ToolName,
					"ruleContent": rule.RuleContent,
				}
			}
			result["rules"] = rules
		}
		if p.Behavior != "" {
			result["behavior"] = string(p.Behavior)
		}

	case PermissionUpdateTypeSetMode:
		// Mode variant requires mode
		if p.Mode != "" {
			result["mode"] = string(p.Mode)
		}

	case PermissionUpdateTypeAddDirectories, PermissionUpdateTypeRemoveDirectories:
		// Directory variants require directories
		if len(p.Directories) > 0 {
			result["directories"] = p.Directories
		}
	}

	return result
}

// ToolPermissionContext contains context information for tool permission callbacks.
type ToolPermissionContext struct {
	Signal      interface{}        // Future: abort signal support
	Suggestions []PermissionUpdate // Permission suggestions from CLI
}

// PermissionResultAllow represents an allow permission result.
type PermissionResultAllow struct {
	Behavior           PermissionBehavior `json:"behavior"`
	UpdatedInput       map[string]interface{} `json:"updated_input,omitempty"`
	UpdatedPermissions []PermissionUpdate     `json:"updated_permissions,omitempty"`
}

// PermissionResultDeny represents a deny permission result.
type PermissionResultDeny struct {
	Behavior  PermissionBehavior `json:"behavior"`
	Message   string             `json:"message,omitempty"`
	Interrupt bool               `json:"interrupt,omitempty"`
}

// PermissionResult is a union type for permission results.
// In Go, we use interface{} to represent union types.
type PermissionResult interface{}

// CanUseTool is the function signature for tool permission callbacks.
// Parameters:
//   - ctx: Context for cancellation
//   - toolName: Name of the tool being used
//   - input: Tool input parameters
//   - permCtx: Permission context with suggestions
//
// Returns:
//   - PermissionResult: Allow or Deny result
//   - error: Any error that occurred
type CanUseTool func(ctx context.Context, toolName string, input map[string]interface{}, permCtx ToolPermissionContext) (PermissionResult, error)
