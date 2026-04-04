package paths

import (
	"os"
	"path/filepath"
)

// PersistentDataDir returns the XDG data directory for a powercode project.
func PersistentDataDir(project string) string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "powercode", project)
}

// HomeDir returns the host path used to persist the provider's container home directory.
func HomeDir(project string) string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "powercode", project+"-home")
}

// NpmGlobalDir returns the npm global packages directory for a project.
func NpmGlobalDir(project string) string {
	return filepath.Join(PersistentDataDir(project), "npm-global")
}

// HistoryDir returns the shell history directory for a project.
func HistoryDir(project string) string {
	return filepath.Join(PersistentDataDir(project), "history")
}
