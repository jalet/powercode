package provider

import (
	"sort"
	"testing"
)

func TestLookup_AllPresets(t *testing.T) {
	for _, name := range []string{"claude", "codex", "gemini", "aider"} {
		p, err := Lookup(name)
		if err != nil {
			t.Errorf("Lookup(%q) error: %v", name, err)
		}
		if p.Name != name {
			t.Errorf("Lookup(%q).Name = %q", name, p.Name)
		}
	}
}

func TestLookup_Unknown(t *testing.T) {
	_, err := Lookup("unknown")
	if err == nil {
		t.Error("expected error for unknown provider")
	}
}

func TestAllProviders_HaveRequiredFields(t *testing.T) {
	for _, name := range Names() {
		p, _ := Lookup(name)
		if p.Name == "" {
			t.Errorf("%s: empty Name", name)
		}
		if p.Runtime != "node" && p.Runtime != "python" && p.Runtime != "claude" {
			t.Errorf("%s: invalid Runtime %q", name, p.Runtime)
		}
		if p.Command == "" {
			t.Errorf("%s: empty Command", name)
		}
		if p.ConfigDir == "" {
			t.Errorf("%s: empty ConfigDir", name)
		}
		if p.APIKeyEnv == "" {
			t.Errorf("%s: empty APIKeyEnv", name)
		}
		if len(p.Domains) == 0 {
			t.Errorf("%s: no Domains", name)
		}
	}
}

func TestNames_Sorted(t *testing.T) {
	names := Names()
	if !sort.StringsAreSorted(names) {
		t.Errorf("Names() not sorted: %v", names)
	}
}

func TestClaude_Domains(t *testing.T) {
	p, _ := Lookup("claude")
	for _, d := range p.Domains {
		if d == "api.anthropic.com" {
			return
		}
	}
	t.Error("claude does not include api.anthropic.com in Domains")
}
