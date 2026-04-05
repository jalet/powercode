package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

const (
	LocalConfigFile  = "powercode.toml"
	GlobalConfigDir  = "powercode"
	GlobalConfigFile = "global.toml"
)

// GlobalConfig is the subset of Config settable in the global config file.
// Project-specific fields (Name, Folders, Plugins, ProviderArgs) are not allowed here.
type GlobalConfig struct {
	Provider   string        `toml:"provider"`
	Image      string        `toml:"image"`
	APIKeyEnv  string        `toml:"api_key_env"`
	AutoUpdate bool          `toml:"auto_update"`
	Firewall   FirewallConfig `toml:"firewall"`
	RTK        RTKConfig     `toml:"rtk"`
	Logging    LoggingConfig `toml:"logging"`
	AWS        AWSConfig     `toml:"aws"`
	Git        GitConfig     `toml:"git"`
}

// Config holds the merged configuration for a powercode project.
type Config struct {
	Name         string         `toml:"name"`
	Provider     string         `toml:"provider"`
	Folders      []string       `toml:"folders"`
	Image        string         `toml:"image"`
	APIKeyEnv    string         `toml:"api_key_env"`
	AutoUpdate   bool           `toml:"auto_update"`
	ProviderArgs []string       `toml:"provider_args"`
	Firewall     FirewallConfig `toml:"firewall"`
	RTK          RTKConfig      `toml:"rtk"`
	Logging      LoggingConfig  `toml:"logging"`
	AWS          AWSConfig      `toml:"aws"`
	Plugins      PluginsConfig  `toml:"plugins"`
	Git          GitConfig      `toml:"git"`
}

// GitConfig controls git integration (SSH agent forwarding, identity).
type GitConfig struct {
	SSHAgent bool `toml:"ssh_agent"`
	GPGAgent bool `toml:"gpg_agent"`
}

// PluginsConfig declares Claude MCP plugins to enable on container start.
type PluginsConfig struct {
	Marketplace    []string         `toml:"marketplace"`
	Custom         []MCPServer      `toml:"custom"`
	Registries     []RegistryConfig `toml:"registries"`
	EnabledPlugins []string         `toml:"enabled_plugins"`
	GitHubTokenEnv string           `toml:"github_token_env"`
}

// RegistryConfig registers a private Claude Code plugin marketplace.
type RegistryConfig struct {
	Name   string `toml:"name"`
	Source string `toml:"source"` // e.g. "github"
	Repo   string `toml:"repo"`   // e.g. "org/repo"
}

// MCPServer defines a custom (non-marketplace) MCP server.
// Env maps container env var names to host env var names whose values are read at runtime.
type MCPServer struct {
	Name    string            `toml:"name"`
	Command string            `toml:"command"`
	Args    []string          `toml:"args"`
	Env     map[string]string `toml:"env"`
}

// FirewallConfig controls the container network firewall.
type FirewallConfig struct {
	Enabled      *bool    `toml:"enabled"`
	ExtraDomains []string `toml:"extra_domains"`
}

// RTKConfig controls RTK (AI coding hooks) integration.
type RTKConfig struct {
	Enabled *bool `toml:"enabled"`
}

// LoggingConfig is a stub for Epic 14 (SIEM logging — not yet implemented).
type LoggingConfig struct {
	Driver  string            `toml:"driver"`
	Tag     string            `toml:"tag"`
	Options map[string]string `toml:"options"`
}

// AWSConfig is a stub for Epic 15 (AWS Bedrock — not yet implemented).
type AWSConfig struct {
	Enabled         bool   `toml:"enabled"`
	Backend         string `toml:"backend"`
	Region          string `toml:"region"`
	AccessKeyEnv    string `toml:"access_key_env"`
	SecretKeyEnv    string `toml:"secret_key_env"`
	SessionTokenEnv string `toml:"session_token_env"`
	SSOProfile      string `toml:"sso_profile"`
	RoleARN         string `toml:"role_arn"`
	RoleSessionName string `toml:"role_session_name"`
}

// Load reads the global config then the local config, merging local over global.
func Load() (*Config, error) {
	global := &GlobalConfig{}
	if err := decodeIfExists(GlobalConfigPath(), global); err != nil {
		return nil, err
	}
	cfg := globalToConfig(global)

	local := &Config{}
	if localPath := findLocalConfig(); localPath != "" {
		if err := decodeIfExists(localPath, local); err != nil {
			return nil, err
		}
	}
	Merge(cfg, local)

	return cfg, nil
}

// globalToConfig converts a GlobalConfig into a Config, copying only the globally-settable fields.
func globalToConfig(g *GlobalConfig) *Config {
	return &Config{
		Provider:   g.Provider,
		Image:      g.Image,
		APIKeyEnv:  g.APIKeyEnv,
		AutoUpdate: g.AutoUpdate,
		Firewall:   g.Firewall,
		RTK:        g.RTK,
		Logging:    g.Logging,
		AWS:        g.AWS,
		Git:        g.Git,
	}
}

// findLocalConfig walks up from the current directory looking for powercode.toml,
// the same way git searches for .git. Returns the path if found, empty string otherwise.
func findLocalConfig() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		candidate := filepath.Join(dir, LocalConfigFile)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func decodeIfExists(path string, dst interface{}) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	_, err := toml.DecodeFile(path, dst)
	return err
}

// Merge applies non-zero fields from src onto dst.
func Merge(dst, src *Config) {
	if src.Name != "" {
		dst.Name = src.Name
	}
	if src.Provider != "" {
		dst.Provider = src.Provider
	}
	if len(src.Folders) > 0 {
		dst.Folders = src.Folders
	}
	if src.Image != "" {
		dst.Image = src.Image
	}
	if src.APIKeyEnv != "" {
		dst.APIKeyEnv = src.APIKeyEnv
	}
	if src.AutoUpdate {
		dst.AutoUpdate = true
	}
	if len(src.ProviderArgs) > 0 {
		dst.ProviderArgs = src.ProviderArgs
	}
	if src.Firewall.Enabled != nil {
		dst.Firewall.Enabled = src.Firewall.Enabled
	}
	if len(src.Firewall.ExtraDomains) > 0 {
		dst.Firewall.ExtraDomains = src.Firewall.ExtraDomains
	}
	if src.RTK.Enabled != nil {
		dst.RTK.Enabled = src.RTK.Enabled
	}
	if src.AWS.Enabled {
		dst.AWS.Enabled = true
	}
	if src.AWS.Backend != "" {
		dst.AWS.Backend = src.AWS.Backend
	}
	if src.AWS.Region != "" {
		dst.AWS.Region = src.AWS.Region
	}
	if src.AWS.AccessKeyEnv != "" {
		dst.AWS.AccessKeyEnv = src.AWS.AccessKeyEnv
	}
	if src.AWS.SecretKeyEnv != "" {
		dst.AWS.SecretKeyEnv = src.AWS.SecretKeyEnv
	}
	if src.AWS.SessionTokenEnv != "" {
		dst.AWS.SessionTokenEnv = src.AWS.SessionTokenEnv
	}
	if src.AWS.SSOProfile != "" {
		dst.AWS.SSOProfile = src.AWS.SSOProfile
	}
	if src.AWS.RoleARN != "" {
		dst.AWS.RoleARN = src.AWS.RoleARN
	}
	if src.AWS.RoleSessionName != "" {
		dst.AWS.RoleSessionName = src.AWS.RoleSessionName
	}
	if len(src.Plugins.Marketplace) > 0 {
		dst.Plugins.Marketplace = src.Plugins.Marketplace
	}
	if len(src.Plugins.Custom) > 0 {
		dst.Plugins.Custom = src.Plugins.Custom
	}
	if len(src.Plugins.Registries) > 0 {
		dst.Plugins.Registries = src.Plugins.Registries
	}
	if len(src.Plugins.EnabledPlugins) > 0 {
		dst.Plugins.EnabledPlugins = src.Plugins.EnabledPlugins
	}
	if src.Plugins.GitHubTokenEnv != "" {
		dst.Plugins.GitHubTokenEnv = src.Plugins.GitHubTokenEnv
	}
	if src.Git.SSHAgent {
		dst.Git.SSHAgent = true
	}
}

// ApplyDefaults fills in zero-value fields with sensible defaults.
func ApplyDefaults(cfg *Config) {
	if cfg.Provider == "" {
		cfg.Provider = "claude"
	}
	if cfg.Image == "" {
		if cfg.Provider == "claude" {
			cfg.Image = "powercode:latest"
		} else {
			cfg.Image = "powercode:" + cfg.Provider
		}
	}
	if cfg.Firewall.Enabled == nil {
		cfg.Firewall.Enabled = BoolPtr(true)
	}
	if cfg.RTK.Enabled == nil {
		cfg.RTK.Enabled = BoolPtr(true)
	}
}

// GlobalConfigPath returns the OS-appropriate global config file path.
func GlobalConfigPath() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, GlobalConfigDir, GlobalConfigFile)
}

// BoolPtr returns a pointer to the given bool value.
func BoolPtr(v bool) *bool {
	return &v
}
