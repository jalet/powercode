package docker

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

	// Secret mounts (API key + AWS creds via files, never plain env vars)
	var cleanups []func()
	apiKeyCleanup, err := secret.Mount(apiKey, &args)
	if err != nil {
		return nil, func() {}, err
	}
	cleanups = append(cleanups, apiKeyCleanup)

	// Non-secret env vars
	rtkEnabled := cfg.RTK.Enabled == nil || *cfg.RTK.Enabled
	if !rtkEnabled {
		args = append(args, "-e", "POWERCODE_RTK_DISABLED=1")
	}
	if !firewallEnabled {
		args = append(args, "-e", "POWERCODE_FIREWALL_DISABLED=1")
	}

	// Collect firewall extra domains (may be extended by AWS)
	extraDomains := cfg.Firewall.ExtraDomains[:]

	// --- AWS Bedrock ---
	if cfg.AWS.Enabled {
		args = append(args, "-e", fmt.Sprintf("POWERCODE_AWS_BACKEND=%s", cfg.AWS.Backend))
		args = append(args, "-e", fmt.Sprintf("POWERCODE_AWS_REGION=%s", cfg.AWS.Region))

		if cfg.AWS.SSOProfile != "" {
			// SSO auth — mount AWS config and SSO token cache read-only
			home, _ := os.UserHomeDir()

			// Mount profile definitions (NOT credentials file)
			awsConfigPath := filepath.Join(home, ".aws", "config")
			if _, err := os.Stat(awsConfigPath); err == nil {
				args = append(args, "-v", fmt.Sprintf("%s:/home/node/.aws/config:ro", awsConfigPath))
			}

			// Mount SSO token cache (short-lived tokens from `aws sso login`)
			awsSSOPath := filepath.Join(home, ".aws", "sso")
			if _, err := os.Stat(awsSSOPath); err == nil {
				args = append(args, "-v", fmt.Sprintf("%s:/home/node/.aws/sso:ro", awsSSOPath))
			}

			args = append(args, "-e", fmt.Sprintf("AWS_PROFILE=%s", cfg.AWS.SSOProfile))

		} else if cfg.AWS.AccessKeyEnv != "" {
			// Static credentials — mount as secret files
			accessKey := os.Getenv(cfg.AWS.AccessKeyEnv)
			secretKey := os.Getenv(cfg.AWS.SecretKeyEnv)
			sessionToken := os.Getenv(cfg.AWS.SessionTokenEnv)

			cleanup, err := secret.MountNamed(accessKey, "aws_access_key_id", &args)
			if err != nil {
				return nil, func() {}, err
			}
			cleanups = append(cleanups, cleanup)

			cleanup, err = secret.MountNamed(secretKey, "aws_secret_key", &args)
			if err != nil {
				return nil, func() {}, err
			}
			cleanups = append(cleanups, cleanup)

			if sessionToken != "" {
				cleanup, err := secret.MountNamed(sessionToken, "aws_session_token", &args)
				if err != nil {
					return nil, func() {}, err
				}
				cleanups = append(cleanups, cleanup)
			}
		}

		// Whitelist Bedrock endpoints in firewall
		region := cfg.AWS.Region
		awsDomains := []string{
			fmt.Sprintf("bedrock-runtime.%s.amazonaws.com", region),
			fmt.Sprintf("bedrock.%s.amazonaws.com", region),
			fmt.Sprintf("sts.%s.amazonaws.com", region),
			"sts.amazonaws.com",
		}
		if cfg.AWS.SSOProfile != "" {
			awsDomains = append(awsDomains,
				fmt.Sprintf("portal.sso.%s.amazonaws.com", region),
				fmt.Sprintf("oidc.%s.amazonaws.com", region),
				"signin.aws.amazon.com",
			)
		}
		extraDomains = append(extraDomains, awsDomains...)
	}

	// npm registry — needed when enabled_plugins or custom servers use npx.
	// Collected here so it feeds into POWERCODE_EXTRA_DOMAINS below.
	if prov.Command == "claude" && needsNPM(cfg) {
		extraDomains = append(extraDomains,
			"registry.npmjs.org",
			"cdn.jsdelivr.net",
		)
	}

	if len(extraDomains) > 0 {
		args = append(args, "-e", "POWERCODE_EXTRA_DOMAINS="+strings.Join(extraDomains, ","))
	}
	if len(prov.Domains) > 0 {
		args = append(args, "-e", "POWERCODE_PROVIDER_DOMAINS="+strings.Join(prov.Domains, ","))
	}
	if cfg.AutoUpdate {
		args = append(args, "-e", "POWERCODE_AUTO_UPDATE=1")
	}

	// SSH agent forwarding
	if cfg.Git.SSHAgent {
		sshSock, sshMount := sshAgentArgs(runtime.GOOS)
		if sshSock != "" {
			args = append(args, "-v", sshMount)
			args = append(args, "-e", "SSH_AUTH_SOCK="+sshSock)
		}
		home, _ := os.UserHomeDir()
		gitconfigPath := filepath.Join(home, ".gitconfig")
		if _, err := os.Stat(gitconfigPath); err == nil {
			args = append(args, "-v", gitconfigPath+":"+prov.HomeDir+"/.gitconfig:ro")
		}
	}

	// GPG agent forwarding
	if cfg.Git.GPGAgent {
		home, _ := os.UserHomeDir()
		hostSock := gpgAgentSocket(runtime.GOOS, home)
		if hostSock != "" {
			if _, err := os.Stat(hostSock); err == nil {
				containerSock := prov.HomeDir + "/.gnupg/S.gpg-agent"
				args = append(args, "-v", hostSock+":"+containerSock)
				args = append(args, "-e", "GNUPGHOME="+prov.HomeDir+"/.gnupg")
				args = append(args, "-e", "POWERCODE_GPG_AGENT=1")
			}
		}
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

	// Plugins
	if prov.Command == "claude" {
		// Custom MCP servers: serialise to JSON and merge into settings.json via entrypoint.
		if len(cfg.Plugins.Custom) > 0 {
			mcpJSON, err := mcpServersJSON(cfg.Plugins.Custom)
			if err != nil {
				return nil, func() {}, err
			}
			args = append(args, "-e", "POWERCODE_MCP_SERVERS="+mcpJSON)
		}
		// Plugin registries + enabled_plugins: serialise and merge into settings.json.
		if len(cfg.Plugins.Registries) > 0 || len(cfg.Plugins.EnabledPlugins) > 0 {
			psJSON, err := pluginSettingsJSON(cfg.Plugins.Registries, cfg.Plugins.EnabledPlugins)
			if err != nil {
				return nil, func() {}, err
			}
			args = append(args, "-e", "POWERCODE_PLUGIN_SETTINGS="+psJSON)
		}
		// GitHub token for private registry background updates.
		if cfg.Plugins.GitHubTokenEnv != "" {
			if tok := os.Getenv(cfg.Plugins.GitHubTokenEnv); tok != "" {
				args = append(args, "-e", "GITHUB_TOKEN="+tok)
			}
		}
	}

	// Image
	args = append(args, cfg.Image)

	// CMD override: provider command + marketplace plugin flags + user provider_args.
	// entrypoint uses exec "$@" so anything here becomes the process command.
	var providerCLIArgs []string
	if prov.Command == "claude" {
		for _, name := range cfg.Plugins.Marketplace {
			providerCLIArgs = append(providerCLIArgs, "--mcp-server", name)
		}
	}
	providerCLIArgs = append(providerCLIArgs, cfg.ProviderArgs...)
	if len(providerCLIArgs) > 0 {
		args = append(args, prov.Command)
		args = append(args, providerCLIArgs...)
	}

	// Combined cleanup function for all secrets
	combinedCleanup := func() {
		for _, c := range cleanups {
			c()
		}
	}

	return args, combinedCleanup, nil
}

// sshAgentArgs returns the container socket path and the -v mount argument for
// SSH agent forwarding. On darwin, Docker Desktop provides a well-known socket
// that proxies the macOS SSH agent; on other platforms the host SSH_AUTH_SOCK
// is mounted directly. Returns empty strings if no socket is available.
func sshAgentArgs(goos string) (containerSock, mountArg string) {
	if goos == "darwin" {
		// Docker Desktop (macOS) proxies the host SSH agent at this path.
		// $SSH_AUTH_SOCK on macOS is a launchd socket that is not accessible
		// inside the Docker Desktop Linux VM, so we cannot bind-mount it.
		const sock = "/run/host-services/ssh-auth.sock"
		return sock, sock + ":" + sock
	}
	if sock := os.Getenv("SSH_AUTH_SOCK"); sock != "" {
		return "/tmp/ssh-agent.sock", sock + ":/tmp/ssh-agent.sock"
	}
	return "", ""
}

// gpgAgentSocket returns the host-side GPG socket path to forward.
// On macOS the extra-socket (~/.gnupg/S.gpg-agent.extra) is designed for
// remote clients; on Linux the standard socket is used directly.
func gpgAgentSocket(goos, home string) string {
	if goos == "darwin" {
		return filepath.Join(home, ".gnupg", "S.gpg-agent.extra")
	}
	return filepath.Join(home, ".gnupg", "S.gpg-agent")
}

// Run executes docker with the given args, attaching stdio.
func Run(args []string) error {
	cmd := exec.Command("docker", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// needsNPM reports whether the config requires npm registry access —
// true when marketplace plugins are enabled or any custom MCP server uses npx.
func needsNPM(cfg *config.Config) bool {
	if len(cfg.Plugins.EnabledPlugins) > 0 {
		return true
	}
	for _, s := range cfg.Plugins.Custom {
		if s.Command == "npx" {
			return true
		}
	}
	return false
}

// mcpServersJSON serialises custom MCP server definitions to the JSON object
// expected by Claude's settings.json .mcpServers key. Env values are resolved
// from host environment variables at call time.
func mcpServersJSON(servers []config.MCPServer) (string, error) {
	type serverDef struct {
		Command string            `json:"command"`
		Args    []string          `json:"args,omitempty"`
		Env     map[string]string `json:"env,omitempty"`
	}
	m := make(map[string]serverDef, len(servers))
	for _, s := range servers {
		var env map[string]string
		if len(s.Env) > 0 {
			env = make(map[string]string, len(s.Env))
			for containerVar, hostVar := range s.Env {
				env[containerVar] = os.Getenv(hostVar)
			}
		}
		m[s.Name] = serverDef{Command: s.Command, Args: s.Args, Env: env}
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "", fmt.Errorf("encoding mcp servers: %w", err)
	}
	return string(b), nil
}

// pluginSettingsJSON builds the JSON object that the entrypoint merges into
// ~/.claude/settings.json under extraKnownMarketplaces and enabledPlugins.
func pluginSettingsJSON(registries []config.RegistryConfig, enabled []string) (string, error) {
	type registrySource struct {
		Source string `json:"source"`
		Repo   string `json:"repo"`
	}
	type registryEntry struct {
		Source registrySource `json:"source"`
	}
	out := struct {
		ExtraKnownMarketplaces map[string]registryEntry `json:"extraKnownMarketplaces,omitempty"`
		EnabledPlugins         map[string]bool          `json:"enabledPlugins,omitempty"`
	}{}

	if len(registries) > 0 {
		out.ExtraKnownMarketplaces = make(map[string]registryEntry, len(registries))
		for _, r := range registries {
			out.ExtraKnownMarketplaces[r.Name] = registryEntry{
				Source: registrySource{Source: r.Source, Repo: r.Repo},
			}
		}
	}
	if len(enabled) > 0 {
		out.EnabledPlugins = make(map[string]bool, len(enabled))
		for _, p := range enabled {
			out.EnabledPlugins[p] = true
		}
	}

	b, err := json.Marshal(out)
	if err != nil {
		return "", fmt.Errorf("encoding plugin settings: %w", err)
	}
	return string(b), nil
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
	_, _ = fmt.Fprintf(w, "  ssh agent\t%v\n", cfg.Git.SSHAgent)
	_, _ = fmt.Fprintf(w, "  gpg agent\t%v\n", cfg.Git.GPGAgent)
	if cfg.AWS.Enabled {
		_, _ = fmt.Fprintf(w, "  aws\t%s (%s)\n", cfg.AWS.Backend, cfg.AWS.Region)
		if cfg.AWS.SSOProfile != "" {
			_, _ = fmt.Fprintf(w, "  aws auth\tSSO profile %q\n", cfg.AWS.SSOProfile)
		} else {
			_, _ = fmt.Fprintf(w, "  aws auth\tstatic credentials\n")
		}
	}
	if len(cfg.Plugins.Marketplace) > 0 {
		_, _ = fmt.Fprintf(w, "  plugins\t%s\n", strings.Join(cfg.Plugins.Marketplace, ", "))
	}
	if len(cfg.Plugins.Custom) > 0 {
		names := make([]string, len(cfg.Plugins.Custom))
		for i, s := range cfg.Plugins.Custom {
			names[i] = s.Name
		}
		_, _ = fmt.Fprintf(w, "  custom mcp\t%s\n", strings.Join(names, ", "))
	}
	if len(cfg.Plugins.Registries) > 0 {
		names := make([]string, len(cfg.Plugins.Registries))
		for i, r := range cfg.Plugins.Registries {
			names[i] = r.Name
		}
		_, _ = fmt.Fprintf(w, "  registries\t%s\n", strings.Join(names, ", "))
	}
	if len(cfg.Plugins.EnabledPlugins) > 0 {
		_, _ = fmt.Fprintf(w, "  enabled plugins\t%s\n", strings.Join(cfg.Plugins.EnabledPlugins, ", "))
	}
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
