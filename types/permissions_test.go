package types

import (
	"context"
	"testing"
)

// TestToolPermissionContext tests ToolPermissionContext struct
func TestToolPermissionContext(t *testing.T) {
	ctx := ToolPermissionContext{
		Signal:      nil,
		Suggestions: []PermissionUpdate{},
	}

	if ctx.Signal != nil {
		t.Error("Signal should be nil")
	}
	if len(ctx.Suggestions) != 0 {
		t.Errorf("Suggestions length = %d, want 0", len(ctx.Suggestions))
	}
}

// TestPermissionResultAllow tests PermissionResultAllow struct
func TestPermissionResultAllow(t *testing.T) {
	result := PermissionResultAllow{
		Behavior:     PermissionBehaviorAllow,
		UpdatedInput: map[string]interface{}{"modified": true},
		UpdatedPermissions: []PermissionUpdate{
			{
				Type:        PermissionUpdateTypeAddRules,
				Destination: PermissionDestinationSession,
			},
		},
	}

	if result.Behavior != PermissionBehaviorAllow {
		t.Errorf("Behavior = %s, want allow", result.Behavior)
	}
	if result.UpdatedInput["modified"] != true {
		t.Error("UpdatedInput[modified] should be true")
	}
	if len(result.UpdatedPermissions) != 1 {
		t.Errorf("UpdatedPermissions length = %d, want 1", len(result.UpdatedPermissions))
	}
}

// TestPermissionResultDeny tests PermissionResultDeny struct
func TestPermissionResultDeny(t *testing.T) {
	result := PermissionResultDeny{
		Behavior:  PermissionBehaviorDeny,
		Message:   "Access denied",
		Interrupt: true,
	}

	if result.Behavior != PermissionBehaviorDeny {
		t.Errorf("Behavior = %s, want deny", result.Behavior)
	}
	if result.Message != "Access denied" {
		t.Errorf("Message = %s, want Access denied", result.Message)
	}
	if !result.Interrupt {
		t.Error("Interrupt should be true")
	}
}

// TestPermissionBehavior tests PermissionBehavior constants
func TestPermissionBehavior(t *testing.T) {
	tests := []struct {
		name     string
		behavior PermissionBehavior
		expected string
	}{
		{"Allow", PermissionBehaviorAllow, "allow"},
		{"Deny", PermissionBehaviorDeny, "deny"},
		{"Ask", PermissionBehaviorAsk, "ask"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.behavior) != tt.expected {
				t.Errorf("PermissionBehavior %s = %s, want %s", tt.name, tt.behavior, tt.expected)
			}
		})
	}
}

// TestPermissionUpdateDestination tests PermissionUpdateDestination constants
func TestPermissionUpdateDestination(t *testing.T) {
	tests := []struct {
		name        string
		destination PermissionUpdateDestination
		expected    string
	}{
		{"UserSettings", PermissionDestinationUserSettings, "userSettings"},
		{"ProjectSettings", PermissionDestinationProjectSettings, "projectSettings"},
		{"LocalSettings", PermissionDestinationLocalSettings, "localSettings"},
		{"Session", PermissionDestinationSession, "session"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.destination) != tt.expected {
				t.Errorf("PermissionUpdateDestination %s = %s, want %s", tt.name, tt.destination, tt.expected)
			}
		})
	}
}

// TestPermissionUpdateType tests PermissionUpdateType constants
func TestPermissionUpdateType(t *testing.T) {
	tests := []struct {
		name       string
		updateType PermissionUpdateType
		expected   string
	}{
		{"AddRules", PermissionUpdateTypeAddRules, "addRules"},
		{"ReplaceRules", PermissionUpdateTypeReplaceRules, "replaceRules"},
		{"RemoveRules", PermissionUpdateTypeRemoveRules, "removeRules"},
		{"SetMode", PermissionUpdateTypeSetMode, "setMode"},
		{"AddDirectories", PermissionUpdateTypeAddDirectories, "addDirectories"},
		{"RemoveDirectories", PermissionUpdateTypeRemoveDirectories, "removeDirectories"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.updateType) != tt.expected {
				t.Errorf("PermissionUpdateType %s = %s, want %s", tt.name, tt.updateType, tt.expected)
			}
		})
	}
}

// TestPermissionRuleValue tests PermissionRuleValue struct
func TestPermissionRuleValue(t *testing.T) {
	rule := PermissionRuleValue{
		ToolName:    "Bash",
		RuleContent: "allow all",
	}

	if rule.ToolName != "Bash" {
		t.Errorf("ToolName = %s, want Bash", rule.ToolName)
	}
	if rule.RuleContent != "allow all" {
		t.Errorf("RuleContent = %s, want allow all", rule.RuleContent)
	}
}

// TestPermissionUpdate tests PermissionUpdate struct
func TestPermissionUpdate(t *testing.T) {
	update := PermissionUpdate{
		Type: PermissionUpdateTypeAddRules,
		Rules: []PermissionRuleValue{
			{ToolName: "Bash", RuleContent: "allow"},
		},
		Behavior:    PermissionBehaviorAllow,
		Destination: PermissionDestinationSession,
	}

	if update.Type != PermissionUpdateTypeAddRules {
		t.Errorf("Type = %s, want addRules", update.Type)
	}
	if len(update.Rules) != 1 {
		t.Errorf("Rules length = %d, want 1", len(update.Rules))
	}
}

// TestPermissionUpdate_ToDict tests PermissionUpdate.ToDict method
func TestPermissionUpdate_ToDict(t *testing.T) {
	tests := []struct {
		name     string
		update   PermissionUpdate
		expected map[string]interface{}
	}{
		{
			name: "AddRules",
			update: PermissionUpdate{
				Type: PermissionUpdateTypeAddRules,
				Rules: []PermissionRuleValue{
					{ToolName: "Bash", RuleContent: "allow"},
				},
				Behavior:    PermissionBehaviorAllow,
				Destination: PermissionDestinationSession,
			},
			expected: map[string]interface{}{
				"type":        "addRules",
				"destination": "session",
				"behavior":    "allow",
			},
		},
		{
			name: "SetMode",
			update: PermissionUpdate{
				Type:        PermissionUpdateTypeSetMode,
				Mode:        PermissionModeBypassPermissions,
				Destination: PermissionDestinationUserSettings,
			},
			expected: map[string]interface{}{
				"type":        "setMode",
				"destination": "userSettings",
				"mode":        "bypassPermissions",
			},
		},
		{
			name: "AddDirectories",
			update: PermissionUpdate{
				Type:        PermissionUpdateTypeAddDirectories,
				Directories: []string{"/home/user", "/tmp"},
				Destination: PermissionDestinationLocalSettings,
			},
			expected: map[string]interface{}{
				"type":        "addDirectories",
				"destination": "localSettings",
				"directories": []string{"/home/user", "/tmp"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.update.ToDict()
			if result["type"] != tt.expected["type"] {
				t.Errorf("type = %v, want %v", result["type"], tt.expected["type"])
			}
			if result["destination"] != tt.expected["destination"] {
				t.Errorf("destination = %v, want %v", result["destination"], tt.expected["destination"])
			}
		})
	}
}

// TestCanUseToolCallback tests CanUseTool callback type
func TestCanUseToolCallback(t *testing.T) {
	// Create a mock CanUseTool callback
	callback := func(ctx context.Context, toolName string, input map[string]interface{}, permCtx ToolPermissionContext) (PermissionResult, error) {
		if toolName == "Bash" {
			return PermissionResultAllow{Behavior: PermissionBehaviorAllow}, nil
		}
		return PermissionResultDeny{Behavior: PermissionBehaviorDeny, Message: "Not allowed"}, nil
	}

	// Test allow case
	result, err := callback(context.Background(), "Bash", nil, ToolPermissionContext{})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if allow, ok := result.(PermissionResultAllow); !ok || allow.Behavior != PermissionBehaviorAllow {
		t.Error("expected PermissionResultAllow with allow behavior")
	}

	// Test deny case
	result, err = callback(context.Background(), "Write", nil, ToolPermissionContext{})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if deny, ok := result.(PermissionResultDeny); !ok || deny.Behavior != PermissionBehaviorDeny {
		t.Error("expected PermissionResultDeny with deny behavior")
	}
}
