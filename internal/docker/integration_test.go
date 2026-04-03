package docker

import (
	"os/exec"
	"strings"
	"testing"
)

func TestIntegration_ImageHasBinaries(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker not in PATH")
	}
	if !ImageExists("powercode:latest") {
		t.Skip("powercode:latest image not built; run `make image` first")
	}

	checks := []string{
		"which claude",
		"which rtk",
		"test -x /usr/local/bin/entrypoint.sh",
		"test -x /usr/local/bin/init-firewall.sh",
		"test -d /usr/local/share/npm-global-seed",
		"test \"$POWERCODE_PROVIDER\" = \"claude\"",
		"test \"$POWERCODE_COMMAND\" = \"claude\"",
	}

	for _, check := range checks {
		cmd := exec.Command("docker", "run", "--rm", "--entrypoint", "sh",
			"powercode:latest", "-c", check)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("check %q failed: %v\n%s", check, err, strings.TrimSpace(string(out)))
		}
	}
}
