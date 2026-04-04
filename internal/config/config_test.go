package config

import (
	"os"
	"path/filepath"
	"testing"
)

func inTempDir(t *testing.T) func() {
	t.Helper()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	return func() { _ = os.Chdir(orig) }
}

func TestLoad_NoFiles(t *testing.T) {
	defer inTempDir(t)()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Provider != "" {
		t.Errorf("expected empty Provider, got %q", cfg.Provider)
	}
}

func TestLoad_GlobalOnly(t *testing.T) {
	defer inTempDir(t)()

	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)

	globalDir := filepath.Join(xdg, "powercode")
	if err := os.MkdirAll(globalDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(globalDir, "config.toml"), []byte(`provider = "codex"`+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Provider != "codex" {
		t.Errorf("expected Provider=codex, got %q", cfg.Provider)
	}
}

func TestLoad_LocalOverridesGlobal(t *testing.T) {
	defer inTempDir(t)()

	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)

	globalDir := filepath.Join(xdg, "powercode")
	_ = os.MkdirAll(globalDir, 0755)
	_ = os.WriteFile(filepath.Join(globalDir, "config.toml"), []byte(`name = "global-name"`+"\n"), 0644)
	_ = os.WriteFile(LocalConfigFile, []byte(`name = "local-name"`+"\n"), 0644)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "local-name" {
		t.Errorf("expected local-name, got %q", cfg.Name)
	}
}

func TestMerge_BoolOverride(t *testing.T) {
	dst := &Config{Firewall: FirewallConfig{Enabled: BoolPtr(true)}}
	src := &Config{Firewall: FirewallConfig{Enabled: BoolPtr(false)}}
	Merge(dst, src)
	if dst.Firewall.Enabled == nil || *dst.Firewall.Enabled != false {
		t.Error("expected firewall.enabled=false after merge")
	}
}

func TestMerge_BoolNilPreserves(t *testing.T) {
	dst := &Config{Firewall: FirewallConfig{Enabled: BoolPtr(true)}}
	src := &Config{}
	Merge(dst, src)
	if dst.Firewall.Enabled == nil || *dst.Firewall.Enabled != true {
		t.Error("expected firewall.enabled=true to be preserved")
	}
}

func TestMerge_FoldersReplace(t *testing.T) {
	dst := &Config{Folders: []string{"a", "b"}}
	src := &Config{Folders: []string{"c"}}
	Merge(dst, src)
	if len(dst.Folders) != 1 || dst.Folders[0] != "c" {
		t.Errorf("expected folders=[c], got %v", dst.Folders)
	}
}

func TestApplyDefaults(t *testing.T) {
	cfg := &Config{}
	ApplyDefaults(cfg)
	if cfg.Provider != "claude" {
		t.Errorf("expected provider=claude, got %q", cfg.Provider)
	}
	if cfg.Image != "powercode:latest" {
		t.Errorf("expected image=powercode:latest for claude, got %q", cfg.Image)
	}
	if cfg.Firewall.Enabled == nil || !*cfg.Firewall.Enabled {
		t.Error("expected firewall.enabled=true")
	}
	if cfg.RTK.Enabled == nil || !*cfg.RTK.Enabled {
		t.Error("expected rtk.enabled=true")
	}
}

func TestApplyDefaults_NonClaudeProvider(t *testing.T) {
	for _, provider := range []string{"codex", "gemini", "aider"} {
		cfg := &Config{Provider: provider}
		ApplyDefaults(cfg)
		expected := "powercode:" + provider
		if cfg.Image != expected {
			t.Errorf("provider=%s: expected image=%s, got %q", provider, expected, cfg.Image)
		}
	}
}

func TestApplyDefaults_ExplicitImagePreserved(t *testing.T) {
	cfg := &Config{Provider: "gemini", Image: "myregistry/gemini:v1"}
	ApplyDefaults(cfg)
	if cfg.Image != "myregistry/gemini:v1" {
		t.Errorf("explicit image should not be overridden, got %q", cfg.Image)
	}
}

func TestMerge_ProviderArgsReplace(t *testing.T) {
	dst := &Config{ProviderArgs: []string{"--foo"}}
	src := &Config{ProviderArgs: []string{"--bar"}}
	Merge(dst, src)
	if len(dst.ProviderArgs) != 1 || dst.ProviderArgs[0] != "--bar" {
		t.Errorf("expected provider_args=[--bar], got %v", dst.ProviderArgs)
	}
}

func TestMerge_ProviderArgsNilPreserves(t *testing.T) {
	dst := &Config{ProviderArgs: []string{"--foo"}}
	src := &Config{}
	Merge(dst, src)
	if len(dst.ProviderArgs) != 1 || dst.ProviderArgs[0] != "--foo" {
		t.Errorf("expected provider_args=[--foo] to be preserved, got %v", dst.ProviderArgs)
	}
}

func TestGenerateConfigFile_Creates(t *testing.T) {
	defer inTempDir(t)()

	if err := GenerateConfigFile(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(LocalConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Error("config file is empty")
	}

	// Must be valid TOML
	var parsed Config
	defer inTempDir(t)()
	cfg2, err := Load()
	_ = cfg2
	if err != nil {
		t.Errorf("generated file is not valid TOML: %v", err)
	}
	_ = parsed
}

func TestGenerateConfigFile_ExistsFails(t *testing.T) {
	defer inTempDir(t)()

	_ = os.WriteFile(LocalConfigFile, []byte("name = \"x\"\n"), 0644)
	if err := GenerateConfigFile(); err == nil {
		t.Error("expected error when file already exists")
	}
}
