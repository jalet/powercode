package docker

import (
	"fmt"
	"os"
	"os/exec"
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

// containerRunning returns true if the named container is running.
func containerRunning(name string) bool {
	cmd := exec.Command("docker", "inspect", "--format", "{{.State.Running}}", name)
	out, err := cmd.Output()
	_ = err
	return string(out) == "true\n"
}

func init() {
	_ = containerRunning
}
