package docker

import (
	"strings"
	"testing"

	"github.com/jalet/powercode/internal/config"
	"github.com/jalet/powercode/internal/paths"
	"github.com/jalet/powercode/internal/provider"
)

func claudeProvider() provider.Provider {
	p, _ := provider.Lookup("claude")
	return p
}

func baseConfig(name string) *config.Config {
	return &config.Config{
		Name:     name,
		Provider: "claude",
		Image:    "powercode:latest",
		Firewall: config.FirewallConfig{Enabled: config.BoolPtr(true)},
		RTK:      config.RTKConfig{Enabled: config.BoolPtr(true)},
	}
}

func buildArgs(t *testing.T, cfg *config.Config, apiKey string, mounts []paths.Mount) []string {
	t.Helper()
	prov := claudeProvider()
	args, cleanup, err := BuildRunArgs(cfg, prov, apiKey, mounts, "/data", "/hist", "/npm", "")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	return args
}

func hasArg(args []string, s string) bool {
	for _, a := range args {
		if a == s {
			return true
		}
	}
	return false
}

func hasArgContaining(args []string, s string) bool {
	for _, a := range args {
		if strings.Contains(a, s) {
			return true
		}
	}
	return false
}

func TestBuildRunArgs_FirewallEnabled(t *testing.T) {
	args := buildArgs(t, baseConfig("proj"), "", nil)
	if !hasArg(args, "--cap-add=NET_ADMIN") {
		t.Error("expected --cap-add=NET_ADMIN when firewall enabled")
	}
	if !hasArg(args, "--cap-add=NET_RAW") {
		t.Error("expected --cap-add=NET_RAW when firewall enabled")
	}
}

func TestBuildRunArgs_FirewallDisabled(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.Firewall.Enabled = config.BoolPtr(false)
	args := buildArgs(t, cfg, "", nil)
	if hasArg(args, "--cap-add=NET_ADMIN") {
		t.Error("unexpected --cap-add=NET_ADMIN when firewall disabled")
	}
	if !hasArgContaining(args, "POWERCODE_FIREWALL_DISABLED=1") {
		t.Error("expected POWERCODE_FIREWALL_DISABLED=1 when firewall disabled")
	}
}

func TestBuildRunArgs_NoApiKey(t *testing.T) {
	args := buildArgs(t, baseConfig("proj"), "", nil)
	for _, a := range args {
		if strings.Contains(a, "POWERCODE_SECRET_FILE") {
			t.Error("unexpected POWERCODE_SECRET_FILE when no API key")
		}
	}
}

func TestBuildRunArgs_WithApiKey(t *testing.T) {
	prov := claudeProvider()
	cfg := baseConfig("proj")
	args, cleanup, err := BuildRunArgs(cfg, prov, "mykey", nil, "/data", "/hist", "/npm", "")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if !hasArgContaining(args, "POWERCODE_SECRET_FILE") {
		t.Error("expected POWERCODE_SECRET_FILE when API key set")
	}
}

func TestBuildRunArgs_ExtraDomains(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.Firewall.ExtraDomains = []string{"pypi.org", "files.pythonhosted.org"}
	args := buildArgs(t, cfg, "", nil)
	if !hasArgContaining(args, "POWERCODE_EXTRA_DOMAINS=") {
		t.Error("expected POWERCODE_EXTRA_DOMAINS env var")
	}
	if !hasArgContaining(args, "pypi.org") {
		t.Error("expected pypi.org in POWERCODE_EXTRA_DOMAINS")
	}
}

func TestBuildRunArgs_ProviderDomains(t *testing.T) {
	args := buildArgs(t, baseConfig("proj"), "", nil)
	if !hasArgContaining(args, "POWERCODE_PROVIDER_DOMAINS=") {
		t.Error("expected POWERCODE_PROVIDER_DOMAINS env var")
	}
	if !hasArgContaining(args, "api.anthropic.com") {
		t.Error("expected api.anthropic.com in POWERCODE_PROVIDER_DOMAINS")
	}
}

func TestBuildRunArgs_Mounts(t *testing.T) {
	mounts := []paths.Mount{
		{HostPath: "/host/src", ContainerPath: "/workspace/src"},
	}
	args := buildArgs(t, baseConfig("proj"), "", mounts)
	if !hasArgContaining(args, "/host/src:/workspace/src") {
		t.Error("expected mount volume arg")
	}
}

func TestBuildRunArgs_AutoUpdate(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.AutoUpdate = true
	args := buildArgs(t, cfg, "", nil)
	if !hasArgContaining(args, "POWERCODE_AUTO_UPDATE=1") {
		t.Error("expected POWERCODE_AUTO_UPDATE=1 when auto_update=true")
	}
}

func TestBuildRunArgs_HomeDir(t *testing.T) {
	prov := claudeProvider()
	cfg := baseConfig("proj")
	args, cleanup, err := BuildRunArgs(cfg, prov, "", nil, "/data", "/hist", "/npm", "/home-data")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	homeIdx, configIdx := -1, -1
	for i, a := range args {
		if a == "/home-data:/home/node" {
			homeIdx = i
		}
		if a == "/data:/home/node/.claude" {
			configIdx = i
		}
	}
	if homeIdx < 0 {
		t.Error("missing home volume mount")
	}
	if configIdx < 0 {
		t.Error("missing config volume mount")
	}
	if homeIdx > configIdx {
		t.Error("home mount must appear before ConfigDir mount")
	}
}

func TestBuildRunArgs_ProviderArgs(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.ProviderArgs = []string{"--dangerously-skip-permissions", "--mcp-server", "github"}
	args := buildArgs(t, cfg, "", nil)
	n := len(args)
	// Expect: ..., "powercode:latest", "claude", "--dangerously-skip-permissions", "--mcp-server", "github"
	if n < 5 {
		t.Fatalf("args too short: %v", args)
	}
	if args[n-5] != "powercode:latest" {
		t.Errorf("expected image at n-5, got %q", args[n-5])
	}
	if args[n-4] != "claude" {
		t.Errorf("expected provider command at n-4, got %q", args[n-4])
	}
	if args[n-3] != "--dangerously-skip-permissions" {
		t.Errorf("expected --dangerously-skip-permissions at n-3, got %q", args[n-3])
	}
	if args[n-2] != "--mcp-server" {
		t.Errorf("expected --mcp-server at n-2, got %q", args[n-2])
	}
	if args[n-1] != "github" {
		t.Errorf("expected github at n-1, got %q", args[n-1])
	}
}

func TestBuildRunArgs_ProviderArgsEmpty(t *testing.T) {
	cfg := baseConfig("proj")
	args := buildArgs(t, cfg, "", nil)
	last := args[len(args)-1]
	if last != "powercode:latest" {
		t.Errorf("expected last arg to be image name when no provider_args, got %q", last)
	}
}

func TestBuildRunArgs_ContainerName(t *testing.T) {
	args := buildArgs(t, baseConfig("myproject"), "", nil)
	expected := "powercode-myproject"
	if !hasArg(args, expected) {
		t.Errorf("expected container name %q in args", expected)
	}
}
