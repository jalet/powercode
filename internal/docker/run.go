package docker

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"text/tabwriter"

	"github.com/jalet/powercode/internal/config"
	"github.com/jalet/powercode/internal/paths"
	"github.com/jalet/powercode/internal/provider"
	"github.com/jalet/powercode/internal/secret"
)

// ContainerPrefix is the prefix for all powercode container names.
const ContainerPrefix = "powercode"

// BuildRunArgs assembles the docker run argument list.
// It returns the args, a cleanup function (removes secret temp file), and any error.
func BuildRunArgs(
	cfg *config.Config,
	prov provider.Provider,
	apiKey string,
	mounts []paths.Mount,
	dataDir, histDir, npmDir, homeDir string,
) ([]string, func(), error) {
	args := []string{
		"run", "--rm", "-it",
		"--name", fmt.Sprintf("%s-%s", ContainerPrefix, cfg.Name),
		"--hostname", cfg.Name,
		"-w", "/workspace",
	}

	firewallEnabled := cfg.Firewall.Enabled == nil || *cfg.Firewall.Enabled
	if firewallEnabled {
		args = append(args, "--cap-add=NET_ADMIN", "--cap-add=NET_RAW")
	}

	// Secret mount (API key via file, never plain env var)
	cleanup, err := secret.Mount(apiKey, &args)
	if err != nil {
		return nil, func() {}, err
	}

	// Non-secret env vars
	rtkEnabled := cfg.RTK.Enabled == nil || *cfg.RTK.Enabled
	if !rtkEnabled {
		args = append(args, "-e", "POWERCODE_RTK_DISABLED=1")
	}
	if !firewallEnabled {
		args = append(args, "-e", "POWERCODE_FIREWALL_DISABLED=1")
	}
	if len(cfg.Firewall.ExtraDomains) > 0 {
		args = append(args, "-e", "POWERCODE_EXTRA_DOMAINS="+strings.Join(cfg.Firewall.ExtraDomains, ","))
	}
	if len(prov.Domains) > 0 {
		args = append(args, "-e", "POWERCODE_PROVIDER_DOMAINS="+strings.Join(prov.Domains, ","))
	}
	if cfg.AutoUpdate {
		args = append(args, "-e", "POWERCODE_AUTO_UPDATE=1")
	}

	// Workspace volume mounts
	for _, m := range mounts {
		args = append(args, "-v", fmt.Sprintf("%s:%s", m.HostPath, m.ContainerPath))
	}

	// Persistent volumes — home first so ConfigDir mount overrides it for that subdirectory
	if homeDir != "" && prov.HomeDir != "" {
		args = append(args, "-v", fmt.Sprintf("%s:%s", homeDir, prov.HomeDir))
	}
	args = append(args, "-v", fmt.Sprintf("%s:%s", dataDir, prov.ConfigDir))
	args = append(args, "-v", fmt.Sprintf("%s:/commandhistory", histDir))
	args = append(args, "-v", fmt.Sprintf("%s:/usr/local/share/npm-global", npmDir))

	// Image
	args = append(args, cfg.Image)

	// CMD override: pass provider command + extra args (entrypoint uses exec "$@")
	if len(cfg.ProviderArgs) > 0 {
		args = append(args, prov.Command)
		args = append(args, cfg.ProviderArgs...)
	}

	return args, cleanup, nil
}

// Run executes docker with the given args, attaching stdio.
func Run(args []string) error {
	cmd := exec.Command("docker", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// PrintSummary prints a formatted launch summary to stdout.
func PrintSummary(cfg *config.Config, prov provider.Provider, mounts []paths.Mount, containerName, apiKey string) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "\n  powercode — launching container")
	_, _ = fmt.Fprintln(w, "  ─────────────────────────────────")
	_, _ = fmt.Fprintf(w, "  project\t%s\n", cfg.Name)
	_, _ = fmt.Fprintf(w, "  provider\t%s\n", prov.Name)
	_, _ = fmt.Fprintf(w, "  image\t%s\n", cfg.Image)
	_, _ = fmt.Fprintf(w, "  container\t%s\n", containerName)
	_, _ = fmt.Fprintf(w, "  firewall\t%v\n", cfg.Firewall.Enabled == nil || *cfg.Firewall.Enabled)
	_, _ = fmt.Fprintf(w, "  rtk\t%v\n", cfg.RTK.Enabled == nil || *cfg.RTK.Enabled)
	if len(cfg.ProviderArgs) > 0 {
		_, _ = fmt.Fprintf(w, "  args\t%s\n", strings.Join(cfg.ProviderArgs, " "))
	}
	if apiKey != "" {
		_, _ = fmt.Fprintf(w, "  api key\tset (via secret file)\n")
	} else {
		_, _ = fmt.Fprintf(w, "  api key\tnot set (interactive login)\n")
	}
	for _, m := range mounts {
		_, _ = fmt.Fprintf(w, "  mount\t%s → %s\n", m.HostPath, m.ContainerPath)
	}
	_, _ = fmt.Fprintln(w)
	_ = w.Flush()
}
