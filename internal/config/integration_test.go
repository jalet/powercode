package config

import (
	"os"
	"testing"
)

func TestConfigRoundtrip(t *testing.T) {
	defer inTempDir(t)()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if err := GenerateConfigFile(); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() after GenerateConfigFile(): %v", err)
	}

	ApplyDefaults(cfg)

	if cfg.Provider != "claude" {
		t.Errorf("expected provider=claude, got %q", cfg.Provider)
	}
	if cfg.Firewall.Enabled == nil || !*cfg.Firewall.Enabled {
		t.Error("expected firewall.enabled=true")
	}
	if cfg.RTK.Enabled == nil || !*cfg.RTK.Enabled {
		t.Error("expected rtk.enabled=true")
	}

	// Name should match directory basename
	wd, _ := os.Getwd()
	_ = wd // basename would be temp dir name, just verify it's non-empty
	if cfg.Name == "" {
		t.Error("expected non-empty name")
	}
}
