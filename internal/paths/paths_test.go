package paths

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveOne_CurrentDir(t *testing.T) {
	wd, _ := os.Getwd()
	got, err := ResolveOne(".")
	if err != nil {
		t.Fatal(err)
	}
	if got != wd {
		t.Errorf("expected %q, got %q", wd, got)
	}
}

func TestResolveOne_HomeExpansion(t *testing.T) {
	home, _ := os.UserHomeDir()
	got, err := ResolveOne("~/")
	if err != nil {
		t.Fatal(err)
	}
	if got != home {
		t.Errorf("expected %q, got %q", home, got)
	}
}

func TestResolveOne_NotExists(t *testing.T) {
	_, err := ResolveOne("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Error("expected error for nonexistent path")
	}
}

func TestResolveOne_NotDir(t *testing.T) {
	tmp := t.TempDir()
	f := filepath.Join(tmp, "file.txt")
	_ = os.WriteFile(f, []byte("x"), 0644)
	_, err := ResolveOne(f)
	if err == nil {
		t.Error("expected error for file path")
	}
}

func TestResolveFolders_Dedup(t *testing.T) {
	tmp := t.TempDir()
	result, err := ResolveFolders([]string{tmp, tmp})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Errorf("expected 1 entry after dedup, got %d", len(result))
	}
}

func TestBuildMounts_Basic(t *testing.T) {
	tmp := t.TempDir()
	mounts := BuildMounts([]string{tmp})
	if len(mounts) != 1 {
		t.Fatalf("expected 1 mount, got %d", len(mounts))
	}
	if mounts[0].HostPath != tmp {
		t.Errorf("unexpected HostPath %q", mounts[0].HostPath)
	}
	base := filepath.Base(tmp)
	expected := "/workspace/" + base
	if mounts[0].ContainerPath != expected {
		t.Errorf("expected ContainerPath %q, got %q", expected, mounts[0].ContainerPath)
	}
}

func TestBuildMounts_DuplicateBasename(t *testing.T) {
	tmp := t.TempDir()
	a := filepath.Join(tmp, "src")
	b := filepath.Join(tmp, "other", "src")
	_ = os.MkdirAll(a, 0755)
	_ = os.MkdirAll(b, 0755)

	mounts := BuildMounts([]string{a, b})
	if len(mounts) != 2 {
		t.Fatalf("expected 2 mounts, got %d", len(mounts))
	}
	if mounts[0].ContainerPath != "/workspace/src" {
		t.Errorf("first mount: %q", mounts[0].ContainerPath)
	}
	if !strings.HasPrefix(mounts[1].ContainerPath, "/workspace/src_") {
		t.Errorf("second mount should be suffixed: %q", mounts[1].ContainerPath)
	}
}

func TestPersistentDataDir_XDG(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmp)
	got := PersistentDataDir("myproject")
	expected := filepath.Join(tmp, "powercode", "myproject")
	if got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}

func TestPersistentDataDir_Default(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	home, _ := os.UserHomeDir()
	got := PersistentDataDir("myproject")
	expected := filepath.Join(home, ".local", "share", "powercode", "myproject")
	if got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}

func TestNpmGlobalDir(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmp)
	got := NpmGlobalDir("proj")
	if !strings.HasSuffix(got, "npm-global") {
		t.Errorf("NpmGlobalDir should end with npm-global, got %q", got)
	}
	if !strings.Contains(got, PersistentDataDir("proj")) {
		t.Errorf("NpmGlobalDir should be under PersistentDataDir")
	}
}
