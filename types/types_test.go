package types

import (
	"testing"
)

func TestPermissionModeConstants(t *testing.T) {
	tests := []struct {
		name  string
		mode  PermissionMode
		value string
	}{
		{"Default", PermissionModeDefault, "default"},
		{"AcceptEdits", PermissionModeAcceptEdits, "acceptEdits"},
		{"Plan", PermissionModePlan, "plan"},
		{"BypassPermissions", PermissionModeBypassPermissions, "bypassPermissions"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.mode) != tt.value {
				t.Errorf("PermissionMode%s = %q; want %q", tt.name, tt.mode, tt.value)
			}
		})
	}
}

func TestSdkBetaConstants(t *testing.T) {
	tests := []struct {
		name  string
		beta  SdkBeta
		value string
	}{
		{"Context1M", SdkBetaContext1M, "context-1m-2025-08-07"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.beta) != tt.value {
				t.Errorf("SdkBeta%s = %q; want %q", tt.name, tt.beta, tt.value)
			}
		})
	}
}

func TestSettingSourceConstants(t *testing.T) {
	tests := []struct {
		name   string
		source SettingSource
		value  string
	}{
		{"User", SettingSourceUser, "user"},
		{"Project", SettingSourceProject, "project"},
		{"Local", SettingSourceLocal, "local"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.source) != tt.value {
				t.Errorf("SettingSource%s = %q; want %q", tt.name, tt.source, tt.value)
			}
		})
	}
}

func TestAgentModelConstants(t *testing.T) {
	tests := []struct {
		name  string
		model AgentModel
		value string
	}{
		{"Sonnet", AgentModelSonnet, "sonnet"},
		{"Opus", AgentModelOpus, "opus"},
		{"Haiku", AgentModelHaiku, "haiku"},
		{"Inherit", AgentModelInherit, "inherit"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.model) != tt.value {
				t.Errorf("AgentModel%s = %q; want %q", tt.name, tt.model, tt.value)
			}
		})
	}
}

func TestAgentDefinition(t *testing.T) {
	tests := []struct {
		name string
		def  AgentDefinition
	}{
		{
			name: "basic definition",
			def: AgentDefinition{
				Description: "A test agent",
				Prompt:      "You are a test agent",
				Tools:       []string{"read", "write"},
				Model:       AgentModelSonnet,
			},
		},
		{
			name: "minimal definition",
			def: AgentDefinition{
				Description: "Minimal",
			},
		},
		{
			name: "with all fields",
			def: AgentDefinition{
				Description: "Full agent",
				Prompt:      "Complete prompt",
				Tools:       []string{"Bash", "Read", "Write", "Edit"},
				Model:       AgentModelOpus,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.def.Description == "" {
				t.Error("AgentDefinition.Description should not be empty")
			}
		})
	}
}

func TestAgentDefinition_ToolsList(t *testing.T) {
	def := AgentDefinition{
		Description: "Test",
		Tools:       []string{"Bash", "Read", "Write"},
	}

	if len(def.Tools) != 3 {
		t.Errorf("AgentDefinition.Tools length = %d; want 3", len(def.Tools))
	}

	expectedTools := []string{"Bash", "Read", "Write"}
	for i, tool := range def.Tools {
		if tool != expectedTools[i] {
			t.Errorf("AgentDefinition.Tools[%d] = %q; want %q", i, tool, expectedTools[i])
		}
	}
}
