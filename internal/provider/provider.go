package provider

import (
	"fmt"
	"sort"
)

// Provider describes a supported AI coding agent.
type Provider struct {
	Name      string   // unique key: "claude", "codex", "gemini", "aider"
	Runtime   string   // "node" or "python" — selects Dockerfile
	Package   string   // npm/pip package name (e.g. "@anthropic-ai/claude-code")
	Install   string   // shell install command
	Command   string   // binary name to exec
	ConfigDir string   // container path for persistent config (e.g. /home/node/.claude)
	HomeDir   string   // container home directory to persist (parent of ConfigDir)
	APIKeyEnv string   // default env var name for the API key
	Domains   []string // firewall whitelist domains
	RTKAgent  string   // rtk init flag ("" = default, "--codex", "none" = skip)
}

var registry = map[string]Provider{}
var aliases = map[string]string{} // alias → canonical name

// Register adds a provider to the registry.
func Register(p Provider) {
	registry[p.Name] = p
}

// Alias registers an alternative name that resolves to an existing provider.
func Alias(alias, canonical string) {
	aliases[alias] = canonical
}

// Lookup returns the provider for the given name (or alias), or an error if unknown.
func Lookup(name string) (Provider, error) {
	if canonical, ok := aliases[name]; ok {
		name = canonical
	}
	p, ok := registry[name]
	if !ok {
		return Provider{}, fmt.Errorf("unknown provider %q; available: %v", name, Names())
	}
	return p, nil
}

// Names returns a sorted list of registered provider names.
func Names() []string {
	names := make([]string, 0, len(registry))
	for n := range registry {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
