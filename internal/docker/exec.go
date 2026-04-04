package docker

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ListContainers returns a formatted list of running powercode containers.
func ListContainers() (string, error) {
	cmd := exec.Command("docker", "ps",
		"--filter", "name="+ContainerPrefix+"-",
		"--format", "table {{.Names}}\t{{.Image}}\t{{.Status}}\t{{.ID}}",
	)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("docker ps: %w", err)
	}
	if len(out) == 0 {
		return "No running powercode containers.", nil
	}
	return string(out), nil
}

// StopContainer stops the container for the given project name.
func StopContainer(projectName string) error {
	name := fmt.Sprintf("%s-%s", ContainerPrefix, projectName)
	cmd := exec.Command("docker", "stop", name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// ShellInto opens an interactive bash shell in the running container.
func ShellInto(projectName string) error {
	name := fmt.Sprintf("%s-%s", ContainerPrefix, projectName)

	// Verify container is running
	check := exec.Command("docker", "inspect", "--format", "{{.State.Running}}", name)
	out, err := check.Output()
	if err != nil || string(out) != "true\n" {
		return fmt.Errorf("container %q is not running", name)
	}

	cmd := exec.Command("docker", "exec", "-it", name, "/bin/bash")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// RTKGain runs `rtk gain --all --format json` inside the project's container
// and returns the raw JSON output. Returns an error if the container is not running
// or if RTK was not built into the image.
func RTKGain(projectName string) ([]byte, error) {
	name := fmt.Sprintf("%s-%s", ContainerPrefix, projectName)
	if !containerRunning(name) {
		return nil, fmt.Errorf("container %q is not running — start it with: powercode run", name)
	}
	// Guard: rtk may be a 0-byte placeholder if the build-time cargo compile failed.
	sizeOut, _ := exec.Command("docker", "exec", name,
		"sh", "-c", "wc -c < /usr/local/bin/rtk 2>/dev/null || echo 0").Output()
	if strings.TrimSpace(string(sizeOut)) == "0" {
		return nil, fmt.Errorf("RTK is not available in this image — rebuild with: powercode build --no-cache")
	}
	cmd := exec.Command("docker", "exec", name,
		"rtk", "gain", "--all", "--format", "json")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("rtk gain: %w", err)
	}
	return out, nil
}

// containerRunning returns true if the named container is running.
func containerRunning(name string) bool {
	cmd := exec.Command("docker", "inspect", "--format", "{{.State.Running}}", name)
	out, err := cmd.Output()
	_ = err
	return string(out) == "true\n"
}
