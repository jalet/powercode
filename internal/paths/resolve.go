package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

// Mount maps a host directory to a container path.
type Mount struct {
	HostPath      string
	ContainerPath string
}

// ResolveOne resolves and validates a single path string.
// It expands ~, makes it absolute, and verifies it is an existing directory.
func ResolveOne(raw string) (string, error) {
	if len(raw) >= 2 && raw[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		raw = filepath.Join(home, raw[2:])
	}

	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("path %q: %w", abs, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("path %q is not a directory", abs)
	}

	return abs, nil
}

// ResolveFolders resolves each path and deduplicates by absolute path.
func ResolveFolders(raw []string) ([]string, error) {
	seen := map[string]struct{}{}
	result := []string{}
	for _, r := range raw {
		abs, err := ResolveOne(r)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[abs]; !ok {
			seen[abs] = struct{}{}
			result = append(result, abs)
		}
	}
	return result, nil
}

// BuildMounts creates container mount specs from resolved host paths.
// Duplicate basenames are disambiguated with a numeric suffix.
func BuildMounts(folders []string) []Mount {
	baseCount := map[string]int{}
	for _, f := range folders {
		base := filepath.Base(f)
		baseCount[base]++
	}

	used := map[string]int{}
	mounts := make([]Mount, 0, len(folders))
	for _, f := range folders {
		base := filepath.Base(f)
		var containerBase string
		if baseCount[base] == 1 {
			containerBase = base
		} else {
			n := used[base]
			if n == 0 {
				containerBase = base
			} else {
				containerBase = fmt.Sprintf("%s_%d", base, n)
			}
			used[base]++
		}
		mounts = append(mounts, Mount{
			HostPath:      f,
			ContainerPath: "/workspace/" + containerBase,
		})
	}
	return mounts
}
