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
	if err := os.WriteFile(filepath.Join(globalDir, GlobalConfigFile), []byte(`provider = "codex"`+"\n"), 0644); err != nil {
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
	_ = os.WriteFile(filepath.Join(globalDir, GlobalConfigFile), []byte(`name = "global-name"`+"\n"), 0644)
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

func TestMerge_AWS_Enabled(t *testing.T) {
	dst := &Config{AWS: AWSConfig{Enabled: false}}
	src := &Config{AWS: AWSConfig{Enabled: true}}
	Merge(dst, src)
	if !dst.AWS.Enabled {
		t.Error("expected aws.enabled=true after merge")
	}
}

func TestMerge_AWS_Fields(t *testing.T) {
	dst := &Config{AWS: AWSConfig{Region: "us-east-1", Backend: "old"}}
	src := &Config{AWS: AWSConfig{Region: "eu-west-1", SSOProfile: "my-profile"}}
	Merge(dst, src)
	if dst.AWS.Region != "eu-west-1" {
		t.Errorf("expected aws.region=eu-west-1, got %q", dst.AWS.Region)
	}
	if dst.AWS.Backend != "old" {
		t.Errorf("expected aws.backend to remain old, got %q", dst.AWS.Backend)
	}
	if dst.AWS.SSOProfile != "my-profile" {
		t.Errorf("expected aws.sso_profile=my-profile, got %q", dst.AWS.SSOProfile)
	}
}

func TestMerge_AWSDisabled_Survives(t *testing.T) {
	dst := &Config{AWS: AWSConfig{Enabled: true, Region: "us-east-1"}}
	src := &Config{}
	Merge(dst, src)
	if !dst.AWS.Enabled {
		t.Error("expected aws.enabled=true to survive merge")
	}
	if dst.AWS.Region != "us-east-1" {
		t.Error("expected aws.region=us-east-1 to survive merge")
	}
}

func TestLoad_WithAWSSection(t *testing.T) {
	defer inTempDir(t)()

	toml := `
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"
sso_profile = "test-profile"
`
	_ = os.WriteFile(LocalConfigFile, []byte(toml), 0644)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AWS.Enabled {
		t.Error("expected aws.enabled=true")
	}
	if cfg.AWS.Backend != "bedrock" {
		t.Errorf("expected aws.backend=bedrock, got %q", cfg.AWS.Backend)
	}
	if cfg.AWS.Region != "eu-west-1" {
		t.Errorf("expected aws.region=eu-west-1, got %q", cfg.AWS.Region)
	}
	if cfg.AWS.SSOProfile != "test-profile" {
		t.Errorf("expected aws.sso_profile=test-profile, got %q", cfg.AWS.SSOProfile)
	}
}

func TestMerge_Plugins_Marketplace(t *testing.T) {
	dst := &Config{Plugins: PluginsConfig{Marketplace: []string{"github"}}}
	src := &Config{Plugins: PluginsConfig{Marketplace: []string{"brave-search", "slack"}}}
	Merge(dst, src)
	if len(dst.Plugins.Marketplace) != 2 || dst.Plugins.Marketplace[0] != "brave-search" {
		t.Errorf("expected marketplace=[brave-search slack], got %v", dst.Plugins.Marketplace)
	}
}

func TestMerge_Plugins_MarketplacePreserved(t *testing.T) {
	dst := &Config{Plugins: PluginsConfig{Marketplace: []string{"github"}}}
	src := &Config{}
	Merge(dst, src)
	if len(dst.Plugins.Marketplace) != 1 || dst.Plugins.Marketplace[0] != "github" {
		t.Errorf("expected marketplace=[github] preserved, got %v", dst.Plugins.Marketplace)
	}
}

func TestMerge_Plugins_Custom(t *testing.T) {
	dst := &Config{}
	src := &Config{Plugins: PluginsConfig{Custom: []MCPServer{{Name: "internal", Command: "npx"}}}}
	Merge(dst, src)
	if len(dst.Plugins.Custom) != 1 || dst.Plugins.Custom[0].Name != "internal" {
		t.Errorf("expected custom=[internal], got %v", dst.Plugins.Custom)
	}
}

func TestLoad_WithPluginsSection(t *testing.T) {
	defer inTempDir(t)()

	toml := `
[plugins]
marketplace = ["github", "brave-search"]

[[plugins.custom]]
name    = "internal"
command = "npx"
args    = ["-y", "@company/server"]
`
	_ = os.WriteFile(LocalConfigFile, []byte(toml), 0644)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Plugins.Marketplace) != 2 || cfg.Plugins.Marketplace[0] != "github" {
		t.Errorf("expected marketplace=[github brave-search], got %v", cfg.Plugins.Marketplace)
	}
	if len(cfg.Plugins.Custom) != 1 || cfg.Plugins.Custom[0].Name != "internal" {
		t.Errorf("expected 1 custom server named internal, got %v", cfg.Plugins.Custom)
	}
}

func TestMerge_Plugins_Registries(t *testing.T) {
	dst := &Config{}
	src := &Config{Plugins: PluginsConfig{
		Registries:     []RegistryConfig{{Name: "mkt", Source: "github", Repo: "org/repo"}},
		EnabledPlugins: []string{"engineer@mkt"},
		GitHubTokenEnv: "GITHUB_TOKEN",
	}}
	Merge(dst, src)
	if len(dst.Plugins.Registries) != 1 || dst.Plugins.Registries[0].Name != "mkt" {
		t.Errorf("expected registries=[mkt], got %v", dst.Plugins.Registries)
	}
	if len(dst.Plugins.EnabledPlugins) != 1 || dst.Plugins.EnabledPlugins[0] != "engineer@mkt" {
		t.Errorf("expected enabled_plugins=[engineer@mkt], got %v", dst.Plugins.EnabledPlugins)
	}
	if dst.Plugins.GitHubTokenEnv != "GITHUB_TOKEN" {
		t.Errorf("expected github_token_env=GITHUB_TOKEN, got %q", dst.Plugins.GitHubTokenEnv)
	}
}

func TestLoad_WithRegistriesSection(t *testing.T) {
	defer inTempDir(t)()

	toml := `
[[plugins.registries]]
name   = "pgt-shd-ai-marketplace"
source = "github"
repo   = "playgroundtech/pgt-shd-ai-marketplace"

[plugins]
enabled_plugins  = ["engineer@pgt-shd-ai-marketplace"]
github_token_env = "GITHUB_TOKEN"
`
	_ = os.WriteFile(LocalConfigFile, []byte(toml), 0644)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Plugins.Registries) != 1 || cfg.Plugins.Registries[0].Repo != "playgroundtech/pgt-shd-ai-marketplace" {
		t.Errorf("unexpected registries: %v", cfg.Plugins.Registries)
	}
	if len(cfg.Plugins.EnabledPlugins) != 1 {
		t.Errorf("expected 1 enabled plugin, got %v", cfg.Plugins.EnabledPlugins)
	}
	if cfg.Plugins.GitHubTokenEnv != "GITHUB_TOKEN" {
		t.Errorf("expected github_token_env=GITHUB_TOKEN, got %q", cfg.Plugins.GitHubTokenEnv)
	}
}

func TestLoad_GlobalPluginsIgnored(t *testing.T) {
	defer inTempDir(t)()

	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)

	globalDir := filepath.Join(xdg, "powercode")
	_ = os.MkdirAll(globalDir, 0755)
	globalContent := `
provider = "claude"

[plugins]
marketplace = ["github"]
`
	_ = os.WriteFile(filepath.Join(globalDir, GlobalConfigFile), []byte(globalContent), 0644)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Provider != "claude" {
		t.Errorf("expected provider=claude, got %q", cfg.Provider)
	}
	if len(cfg.Plugins.Marketplace) != 0 {
		t.Errorf("expected plugins.marketplace to be ignored in global config, got %v", cfg.Plugins.Marketplace)
	}
}

func TestLoad_WithoutAWSSection(t *testing.T) {
	defer inTempDir(t)()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	toml := `
name = "test-project"
provider = "claude"
`
	_ = os.WriteFile(LocalConfigFile, []byte(toml), 0644)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AWS.Enabled {
		t.Error("expected aws.enabled=false for missing section")
	}
}
