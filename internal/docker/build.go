package docker

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jalet/powercode/internal/provider"
)

// ImageExists returns true if the named Docker image is present locally.
func ImageExists(image string) bool {
	cmd := exec.Command("docker", "image", "inspect", image)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run() == nil
}

// EnsureImage builds the image if it does not already exist.
func EnsureImage(image string, prov provider.Provider, fsys embed.FS) error {
	if ImageExists(image) {
		return nil
	}
	return Build(false, image, prov, fsys)
}

// Build extracts the embedded build context to a temp dir and runs docker build.
// Provider fields determine which Dockerfile is used and which --build-arg values
// are passed (PROVIDER_NAME, PROVIDER_PACKAGE, PROVIDER_COMMAND, RTK_AGENT).
func Build(noCache bool, image string, prov provider.Provider, fsys embed.FS) error {
	tmp, err := os.MkdirTemp("", "powercode-build-*")
	if err != nil {
		return fmt.Errorf("creating build temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	// extractFS strips the leading "build_context/" prefix so files land at tmp root.
	if err := extractFS(fsys, tmp); err != nil {
		return fmt.Errorf("extracting build context: %w", err)
	}

	dockerfile := filepath.Join(tmp, "Dockerfile.node")
	switch prov.Runtime {
	case "claude":
		dockerfile = filepath.Join(tmp, "Dockerfile.claude")
	case "python":
		dockerfile = filepath.Join(tmp, "Dockerfile.python")
	}

	// --load is required with the docker-container buildx driver to store the
	// result in the local Docker image store rather than only the build cache.
	args := []string{
		"build", "-f", dockerfile, "--load", "-t", image,
		"--build-arg", "PROVIDER_NAME=" + prov.Name,
		"--build-arg", "PROVIDER_COMMAND=" + prov.Command,
		"--build-arg", "RTK_AGENT=" + prov.RTKAgent,
	}
	if prov.Package != "" {
		args = append(args,
			"--build-arg", "PROVIDER_PACKAGE="+prov.Package,
			"--build-arg", "PROVIDER_VERSION=latest",
		)
	}
	if noCache {
		args = append(args, "--no-cache")
	}
	args = append(args, tmp)

	cmd := exec.Command("docker", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// extractFS copies embedded files to dst, stripping the leading "build_context/" prefix.
func extractFS(fsys embed.FS, dst string) error {
	const prefix = "build_context"
	return fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Strip the embed root dir from the target path.
		rel := strings.TrimPrefix(path, prefix)
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			rel = "."
		}
		target := filepath.Join(dst, rel)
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
