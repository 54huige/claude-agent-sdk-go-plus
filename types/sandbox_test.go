package types

import (
	"testing"
)

func TestSandboxSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings SandboxSettings
	}{
		{
			name: "enabled sandbox",
			settings: SandboxSettings{
				Enabled:                   true,
				AutoAllowBashIfSandboxed:  true,
				ExcludedCommands:          []string{"rm", "sudo"},
				AllowUnsandboxedCommands:  false,
				EnableWeakerNestedSandbox: false,
			},
		},
		{
			name: "disabled sandbox",
			settings: SandboxSettings{
				Enabled: false,
			},
		},
		{
			name: "with network config",
			settings: SandboxSettings{
				Enabled: true,
				Network: &SandboxNetworkConfig{
					AllowUnixSockets:    []string{"/var/run/docker.sock"},
					AllowAllUnixSockets: false,
					AllowLocalBinding:   true,
					HTTPProxyPort:       8080,
					SocksProxyPort:      1080,
				},
			},
		},
		{
			name: "with ignore violations",
			settings: SandboxSettings{
				Enabled: true,
				IgnoreViolations: &SandboxIgnoreViolations{
					File:    []string{"/tmp/*"},
					Network: []string{"localhost:*"},
				},
			},
		},
		{
			name: "full config",
			settings: SandboxSettings{
				Enabled:                   true,
				AutoAllowBashIfSandboxed:  true,
				ExcludedCommands:          []string{"rm -rf", "sudo"},
				AllowUnsandboxedCommands:  true,
				EnableWeakerNestedSandbox: true,
				Network: &SandboxNetworkConfig{
					AllowAllUnixSockets: true,
					AllowLocalBinding:   true,
				},
				IgnoreViolations: &SandboxIgnoreViolations{
					File:    []string{"/home/*"},
					Network: []string{"*:443"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Just verify the struct can be created and accessed
			_ = tt.settings.Enabled
		})
	}
}

func TestSandboxNetworkConfig(t *testing.T) {
	tests := []struct {
		name   string
		config SandboxNetworkConfig
	}{
		{
			name: "allow specific sockets",
			config: SandboxNetworkConfig{
				AllowUnixSockets: []string{"/var/run/docker.sock", "/tmp/mysql.sock"},
			},
		},
		{
			name: "allow all sockets",
			config: SandboxNetworkConfig{
				AllowAllUnixSockets: true,
			},
		},
		{
			name: "with proxy ports",
			config: SandboxNetworkConfig{
				HTTPProxyPort:  8080,
				SocksProxyPort: 1080,
			},
		},
		{
			name: "allow local binding",
			config: SandboxNetworkConfig{
				AllowLocalBinding: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify fields are accessible
			_ = tt.config.AllowUnixSockets
			_ = tt.config.AllowAllUnixSockets
			_ = tt.config.AllowLocalBinding
			_ = tt.config.HTTPProxyPort
			_ = tt.config.SocksProxyPort
		})
	}
}

func TestSandboxIgnoreViolations(t *testing.T) {
	tests := []struct {
		name       string
		violations SandboxIgnoreViolations
	}{
		{
			name: "file violations",
			violations: SandboxIgnoreViolations{
				File: []string{"/tmp/*", "/var/log/*"},
			},
		},
		{
			name: "network violations",
			violations: SandboxIgnoreViolations{
				Network: []string{"localhost:*", "127.0.0.1:*"},
			},
		},
		{
			name: "both violations",
			violations: SandboxIgnoreViolations{
				File:    []string{"/home/user/*"},
				Network: []string{"*:443", "*:80"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify fields are accessible
			_ = tt.violations.File
			_ = tt.violations.Network
		})
	}
}

func TestSandboxSettings_Enabled(t *testing.T) {
	tests := []struct {
		name    string
		enabled bool
	}{
		{"enabled", true},
		{"disabled", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := SandboxSettings{Enabled: tt.enabled}
			if settings.Enabled != tt.enabled {
				t.Errorf("SandboxSettings.Enabled = %v; want %v", settings.Enabled, tt.enabled)
			}
		})
	}
}

func TestSandboxSettings_ExcludedCommands(t *testing.T) {
	commands := []string{"rm", "sudo", "chmod"}
	settings := SandboxSettings{
		Enabled:          true,
		ExcludedCommands: commands,
	}

	if len(settings.ExcludedCommands) != len(commands) {
		t.Errorf("len(ExcludedCommands) = %d; want %d", len(settings.ExcludedCommands), len(commands))
	}

	for i, cmd := range settings.ExcludedCommands {
		if cmd != commands[i] {
			t.Errorf("ExcludedCommands[%d] = %q; want %q", i, cmd, commands[i])
		}
	}
}
