package secret

import (
	"os"
	"strings"
	"testing"
)

func TestMount_WithKey(t *testing.T) {
	args := []string{}
	cleanup, err := Mount("myapikey", &args)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	// Find the temp file from the -v arg
	var tmpFile string
	for i, a := range args {
		if a == "-v" && i+1 < len(args) {
			// format: /tmp/file:/run/secrets/...:ro
			parts := strings.SplitN(args[i+1], ":", 2)
			tmpFile = parts[0]
		}
	}
	if tmpFile == "" {
		t.Fatal("no -v arg found")
	}

	// Check permissions
	info, err := os.Stat(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected 0600, got %o", info.Mode().Perm())
	}

	// Check content
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "myapikey" {
		t.Errorf("unexpected content: %q", string(data))
	}

	// Check args
	hasVolume := false
	hasEnv := false
	for _, a := range args {
		if strings.Contains(a, MountPath) && strings.HasSuffix(a, ":ro") {
			hasVolume = true
		}
		if strings.Contains(a, "POWERCODE_SECRET_FILE") {
			hasEnv = true
		}
	}
	if !hasVolume {
		t.Error("missing -v arg with MountPath")
	}
	if !hasEnv {
		t.Error("missing -e POWERCODE_SECRET_FILE arg")
	}
}

func TestMount_Empty(t *testing.T) {
	args := []string{}
	cleanup, err := Mount("", &args)
	if err != nil {
		t.Fatal(err)
	}
	cleanup()
	if len(args) != 0 {
		t.Errorf("expected no args for empty key, got %v", args)
	}
}

func TestMount_Cleanup(t *testing.T) {
	args := []string{}
	cleanup, err := Mount("key", &args)
	if err != nil {
		t.Fatal(err)
	}

	var tmpFile string
	for i, a := range args {
		if a == "-v" && i+1 < len(args) {
			parts := strings.SplitN(args[i+1], ":", 2)
			tmpFile = parts[0]
		}
	}

	cleanup()

	if _, err := os.Stat(tmpFile); !os.IsNotExist(err) {
		t.Error("temp file should be removed after cleanup")
	}
}

func TestResolveAPIKey_FlagWins(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "env-key")
	t.Setenv("MY_KEY", "my-env-key")
	got := ResolveAPIKey("MY_KEY", "flag-key")
	if got != "flag-key" {
		t.Errorf("expected flag-key, got %q", got)
	}
}

func TestResolveAPIKey_ConfigEnv(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("CUSTOM_KEY", "custom-value")
	got := ResolveAPIKey("CUSTOM_KEY", "")
	if got != "custom-value" {
		t.Errorf("expected custom-value, got %q", got)
	}
}

func TestResolveAPIKey_FallbackEnv(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "fallback-key")
	got := ResolveAPIKey("", "")
	if got != "fallback-key" {
		t.Errorf("expected fallback-key, got %q", got)
	}
}

func TestResolveAPIKey_Empty(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	got := ResolveAPIKey("", "")
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestMountNamed_WithValue(t *testing.T) {
	args := []string{}
	cleanup, err := MountNamed("mysecret", "aws_key", &args)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	// Find the temp file from the -v arg
	var tmpFile string
	for i, a := range args {
		if a == "-v" && i+1 < len(args) {
			// format: /tmp/file:/run/secrets/aws_key:ro
			parts := strings.SplitN(args[i+1], ":", 2)
			tmpFile = parts[0]
		}
	}
	if tmpFile == "" {
		t.Fatal("no -v arg found")
	}

	// Check permissions
	info, err := os.Stat(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected 0600, got %o", info.Mode().Perm())
	}

	// Check content
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "mysecret" {
		t.Errorf("unexpected content: %q", string(data))
	}

	// Check args
	hasVolume := false
	hasEnv := false
	for _, a := range args {
		if strings.Contains(a, "/run/secrets/aws_key") && strings.HasSuffix(a, ":ro") {
			hasVolume = true
		}
		if strings.Contains(a, "POWERCODE_SECRET_AWS_KEY") {
			hasEnv = true
		}
	}
	if !hasVolume {
		t.Error("missing -v arg with /run/secrets/aws_key")
	}
	if !hasEnv {
		t.Error("missing -e POWERCODE_SECRET_AWS_KEY arg")
	}
}

func TestMountNamed_Empty(t *testing.T) {
	args := []string{}
	cleanup, err := MountNamed("", "aws_key", &args)
	if err != nil {
		t.Fatal(err)
	}
	cleanup()
	if len(args) != 0 {
		t.Errorf("expected no args for empty value, got %v", args)
	}
}

func TestMountNamed_MultipleSecrets(t *testing.T) {
	args := []string{}

	// Mount three secrets
	cleanup1, err := MountNamed("key1", "aws_access", &args)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup1()

	cleanup2, err := MountNamed("key2", "aws_secret", &args)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup2()

	cleanup3, err := MountNamed("key3", "aws_session", &args)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup3()

	// Should have 6 -v args and 3 -e args
	volumeCount := 0
	envCount := 0
	for i, a := range args {
		if a == "-v" && i+1 < len(args) {
			volumeCount++
		}
		if a == "-e" && i+1 < len(args) {
			if strings.Contains(args[i+1], "POWERCODE_SECRET_") {
				envCount++
			}
		}
	}
	if volumeCount != 3 {
		t.Errorf("expected 3 volume mounts, got %d", volumeCount)
	}
	if envCount != 3 {
		t.Errorf("expected 3 env vars, got %d", envCount)
	}
}
