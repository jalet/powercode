package docker

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// ImageExists returns true if the named Docker image is present locally.
func ImageExists(image string) bool {
	cmd := exec.Command("docker", "image", "inspect", image)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run() == nil
}

// EnsureImage builds the image if it does not already exist.
func EnsureImage(image string, fsys embed.FS) error {
	if ImageExists(image) {
		return nil
	}
	return Build(false, fsys)
}

// Build extracts the embedded build context to a temp dir and runs docker build.
func Build(noCache bool, fsys embed.FS) error {
	tmp, err := os.MkdirTemp("", "powercode-build-*")
	if err != nil {
		return fmt.Errorf("creating build temp dir: %w", err)
	}
	defer os.RemoveAll(tmp)

	if err := extractFS(fsys, tmp); err != nil {
		return fmt.Errorf("extracting build context: %w", err)
	}

	args := []string{"build", "-t", "powercode:latest", tmp}
	if noCache {
		args = append([]string{"build", "--no-cache", "-t", "powercode:latest", tmp}, args[4:]...)
		args = []string{"build", "--no-cache", "-t", "powercode:latest", tmp}
	}

	cmd := exec.Command("docker", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func extractFS(fsys embed.FS, dst string) error {
	return fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, path)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := fsys.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
}
