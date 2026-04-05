package docker

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jalet/powercode/internal/config"
	"github.com/jalet/powercode/internal/paths"
	"github.com/jalet/powercode/internal/provider"
)

func claudeProvider() provider.Provider {
	p, _ := provider.Lookup("claude")
	return p
}

func baseConfig(name string) *config.Config {
	return &config.Config{
		Name:     name,
		Provider: "claude",
		Image:    "powercode:latest",
		Firewall: config.FirewallConfig{Enabled: config.BoolPtr(true)},
		RTK:      config.RTKConfig{Enabled: config.BoolPtr(true)},
	}
}

func buildArgs(t *testing.T, cfg *config.Config, apiKey string, mounts []paths.Mount) []string {
	t.Helper()
	prov := claudeProvider()
	args, cleanup, err := BuildRunArgs(cfg, prov, apiKey, mounts, "/data", "/hist", "/npm", "")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	return args
}

func hasArg(args []string, s string) bool {
	for _, a := range args {
		if a == s {
			return true
		}
	}
	return false
}

func hasArgContaining(args []string, s string) bool {
	for _, a := range args {
		if strings.Contains(a, s) {
			return true
		}
	}
	return false
}

func TestBuildRunArgs_FirewallEnabled(t *testing.T) {
	args := buildArgs(t, baseConfig("proj"), "", nil)
	if !hasArg(args, "--cap-add=NET_ADMIN") {
		t.Error("expected --cap-add=NET_ADMIN when firewall enabled")
	}
	if !hasArg(args, "--cap-add=NET_RAW") {
		t.Error("expected --cap-add=NET_RAW when firewall enabled")
	}
}

func TestBuildRunArgs_FirewallDisabled(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.Firewall.Enabled = config.BoolPtr(false)
	args := buildArgs(t, cfg, "", nil)
	if hasArg(args, "--cap-add=NET_ADMIN") {
		t.Error("unexpected --cap-add=NET_ADMIN when firewall disabled")
	}
	if !hasArgContaining(args, "POWERCODE_FIREWALL_DISABLED=1") {
		t.Error("expected POWERCODE_FIREWALL_DISABLED=1 when firewall disabled")
	}
}

func TestBuildRunArgs_NoApiKey(t *testing.T) {
	args := buildArgs(t, baseConfig("proj"), "", nil)
	for _, a := range args {
		if strings.Contains(a, "POWERCODE_SECRET_FILE") {
			t.Error("unexpected POWERCODE_SECRET_FILE when no API key")
		}
	}
}

func TestBuildRunArgs_WithApiKey(t *testing.T) {
	prov := claudeProvider()
	cfg := baseConfig("proj")
	args, cleanup, err := BuildRunArgs(cfg, prov, "mykey", nil, "/data", "/hist", "/npm", "")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if !hasArgContaining(args, "POWERCODE_SECRET_FILE") {
		t.Error("expected POWERCODE_SECRET_FILE when API key set")
	}
}

func TestBuildRunArgs_ExtraDomains(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.Firewall.ExtraDomains = []string{"pypi.org", "files.pythonhosted.org"}
	args := buildArgs(t, cfg, "", nil)
	if !hasArgContaining(args, "POWERCODE_EXTRA_DOMAINS=") {
		t.Error("expected POWERCODE_EXTRA_DOMAINS env var")
	}
	if !hasArgContaining(args, "pypi.org") {
		t.Error("expected pypi.org in POWERCODE_EXTRA_DOMAINS")
	}
}

func TestBuildRunArgs_ProviderDomains(t *testing.T) {
	args := buildArgs(t, baseConfig("proj"), "", nil)
	if !hasArgContaining(args, "POWERCODE_PROVIDER_DOMAINS=") {
		t.Error("expected POWERCODE_PROVIDER_DOMAINS env var")
	}
	if !hasArgContaining(args, "api.anthropic.com") {
		t.Error("expected api.anthropic.com in POWERCODE_PROVIDER_DOMAINS")
	}
}

func TestBuildRunArgs_Mounts(t *testing.T) {
	mounts := []paths.Mount{
		{HostPath: "/host/src", ContainerPath: "/workspace/src"},
	}
	args := buildArgs(t, baseConfig("proj"), "", mounts)
	if !hasArgContaining(args, "/host/src:/workspace/src") {
		t.Error("expected mount volume arg")
	}
}

func TestBuildRunArgs_AutoUpdate(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.AutoUpdate = true
	args := buildArgs(t, cfg, "", nil)
	if !hasArgContaining(args, "POWERCODE_AUTO_UPDATE=1") {
		t.Error("expected POWERCODE_AUTO_UPDATE=1 when auto_update=true")
	}
}

func TestBuildRunArgs_HomeDir(t *testing.T) {
	prov := claudeProvider()
	cfg := baseConfig("proj")
	args, cleanup, err := BuildRunArgs(cfg, prov, "", nil, "/data", "/hist", "/npm", "/home-data")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	homeIdx, configIdx := -1, -1
	for i, a := range args {
		if a == "/home-data:/home/node" {
			homeIdx = i
		}
		if a == "/data:/home/node/.claude" {
			configIdx = i
		}
	}
	if homeIdx < 0 {
		t.Error("missing home volume mount")
	}
	if configIdx < 0 {
		t.Error("missing config volume mount")
	}
	if homeIdx > configIdx {
		t.Error("home mount must appear before ConfigDir mount")
	}
}

func TestBuildRunArgs_ProviderArgs(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.ProviderArgs = []string{"--dangerously-skip-permissions", "--mcp-server", "github"}
	args := buildArgs(t, cfg, "", nil)
	n := len(args)
	// Expect: ..., "powercode:latest", "claude", "--dangerously-skip-permissions", "--mcp-server", "github"
	if n < 5 {
		t.Fatalf("args too short: %v", args)
	}
	if args[n-5] != "powercode:latest" {
		t.Errorf("expected image at n-5, got %q", args[n-5])
	}
	if args[n-4] != "claude" {
		t.Errorf("expected provider command at n-4, got %q", args[n-4])
	}
	if args[n-3] != "--dangerously-skip-permissions" {
		t.Errorf("expected --dangerously-skip-permissions at n-3, got %q", args[n-3])
	}
	if args[n-2] != "--mcp-server" {
		t.Errorf("expected --mcp-server at n-2, got %q", args[n-2])
	}
	if args[n-1] != "github" {
		t.Errorf("expected github at n-1, got %q", args[n-1])
	}
}

func TestBuildRunArgs_ProviderArgsEmpty(t *testing.T) {
	cfg := baseConfig("proj")
	args := buildArgs(t, cfg, "", nil)
	last := args[len(args)-1]
	if last != "powercode:latest" {
		t.Errorf("expected last arg to be image name when no provider_args, got %q", last)
	}
}

func TestBuildRunArgs_ContainerName(t *testing.T) {
	args := buildArgs(t, baseConfig("myproject"), "", nil)
	expected := "powercode-myproject"
	if !hasArg(args, expected) {
		t.Errorf("expected container name %q in args", expected)
	}
}

func TestBuildRunArgs_AWSDisabled(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.AWS.Enabled = false
	args := buildArgs(t, cfg, "", nil)

	// Should have no AWS-related env vars
	for _, a := range args {
		if strings.Contains(a, "POWERCODE_AWS") {
			t.Errorf("unexpected AWS arg when disabled: %q", a)
		}
	}
}

func TestBuildRunArgs_AWSStatic(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test-access-key")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test-secret-key")

	cfg := baseConfig("proj")
	cfg.AWS.Enabled = true
	cfg.AWS.Backend = "bedrock"
	cfg.AWS.Region = "eu-west-1"
	cfg.AWS.AccessKeyEnv = "AWS_ACCESS_KEY_ID"
	cfg.AWS.SecretKeyEnv = "AWS_SECRET_ACCESS_KEY"

	args := buildArgs(t, cfg, "", nil)

	// Check backend and region env vars
	if !hasArgContaining(args, "POWERCODE_AWS_BACKEND=bedrock") {
		t.Error("expected POWERCODE_AWS_BACKEND=bedrock")
	}
	if !hasArgContaining(args, "POWERCODE_AWS_REGION=eu-west-1") {
		t.Error("expected POWERCODE_AWS_REGION=eu-west-1")
	}

	// Check secret mounts (should have aws_access_key_id and aws_secret_key)
	hasAccessKeyMount := false
	hasSecretKeyMount := false
	for _, a := range args {
		if strings.Contains(a, "/run/secrets/aws_access_key_id") {
			hasAccessKeyMount = true
		}
		if strings.Contains(a, "/run/secrets/aws_secret_key") {
			hasSecretKeyMount = true
		}
	}
	if !hasAccessKeyMount {
		t.Error("expected /run/secrets/aws_access_key_id mount")
	}
	if !hasSecretKeyMount {
		t.Error("expected /run/secrets/aws_secret_key mount")
	}

	// Check AWS domains in POWERCODE_EXTRA_DOMAINS
	if !hasArgContaining(args, "bedrock-runtime.eu-west-1.amazonaws.com") {
		t.Error("expected bedrock-runtime domain in POWERCODE_EXTRA_DOMAINS")
	}
	if !hasArgContaining(args, "sts.eu-west-1.amazonaws.com") {
		t.Error("expected sts domain in POWERCODE_EXTRA_DOMAINS")
	}
	if !hasArgContaining(args, "sts.amazonaws.com") {
		t.Error("expected global sts domain in POWERCODE_EXTRA_DOMAINS")
	}
}

func TestBuildRunArgs_AWSSSO(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.AWS.Enabled = true
	cfg.AWS.Backend = "bedrock"
	cfg.AWS.Region = "us-east-1"
	cfg.AWS.SSOProfile = "my-profile"

	args := buildArgs(t, cfg, "", nil)

	// Check AWS_PROFILE env var
	if !hasArgContaining(args, "AWS_PROFILE=my-profile") {
		t.Error("expected AWS_PROFILE=my-profile env var")
	}

	// Check no static credential mounts
	for _, a := range args {
		if strings.Contains(a, "/run/secrets/aws_access_key_id") {
			t.Error("unexpected aws_access_key_id mount for SSO")
		}
		if strings.Contains(a, "/run/secrets/aws_secret_key") {
			t.Error("unexpected aws_secret_key mount for SSO")
		}
	}

	// Check AWS SSO domains
	if !hasArgContaining(args, "portal.sso.us-east-1.amazonaws.com") {
		t.Error("expected portal.sso domain in POWERCODE_EXTRA_DOMAINS")
	}
	if !hasArgContaining(args, "oidc.us-east-1.amazonaws.com") {
		t.Error("expected oidc domain in POWERCODE_EXTRA_DOMAINS")
	}
	if !hasArgContaining(args, "signin.aws.amazon.com") {
		t.Error("expected signin domain in POWERCODE_EXTRA_DOMAINS")
	}
}

func TestBuildRunArgs_AWSFirewallDomains_Static(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "key")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")

	cfg := baseConfig("proj")
	cfg.AWS.Enabled = true
	cfg.AWS.Backend = "bedrock"
	cfg.AWS.Region = "ap-south-1"
	cfg.AWS.AccessKeyEnv = "AWS_ACCESS_KEY_ID"
	cfg.AWS.SecretKeyEnv = "AWS_SECRET_ACCESS_KEY"

	args := buildArgs(t, cfg, "", nil)

	// Should have bedrock and sts domains
	domainStr := ""
	for i, a := range args {
		if a == "-e" && i+1 < len(args) && strings.HasPrefix(args[i+1], "POWERCODE_EXTRA_DOMAINS=") {
			domainStr = args[i+1]
			break
		}
	}

	if !strings.Contains(domainStr, "bedrock-runtime.ap-south-1.amazonaws.com") {
		t.Error("expected region-specific bedrock-runtime domain")
	}
	if !strings.Contains(domainStr, "sts.ap-south-1.amazonaws.com") {
		t.Error("expected region-specific sts domain")
	}

	// Should NOT have SSO domains
	if strings.Contains(domainStr, "portal.sso") {
		t.Error("unexpected portal.sso domain for static auth")
	}
	if strings.Contains(domainStr, "oidc") {
		t.Error("unexpected oidc domain for static auth")
	}
}

func TestBuildRunArgs_MarketplacePlugins(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.Plugins.Marketplace = []string{"github", "brave-search"}
	args := buildArgs(t, cfg, "", nil)

	// Expect: ..., image, claude, --mcp-server, github, --mcp-server, brave-search
	n := len(args)
	if n < 6 {
		t.Fatalf("args too short: %v", args)
	}
	if args[n-6] != "powercode:latest" {
		t.Errorf("expected image at n-6, got %q", args[n-6])
	}
	if args[n-5] != "claude" {
		t.Errorf("expected claude at n-5, got %q", args[n-5])
	}
	if args[n-4] != "--mcp-server" || args[n-3] != "github" {
		t.Errorf("expected --mcp-server github at n-4/n-3, got %q %q", args[n-4], args[n-3])
	}
	if args[n-2] != "--mcp-server" || args[n-1] != "brave-search" {
		t.Errorf("expected --mcp-server brave-search at n-2/n-1, got %q %q", args[n-2], args[n-1])
	}
}

func TestBuildRunArgs_MarketplaceBeforeProviderArgs(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.Plugins.Marketplace = []string{"github"}
	cfg.ProviderArgs = []string{"--dangerously-skip-permissions"}
	args := buildArgs(t, cfg, "", nil)

	// Order must be: image, claude, --mcp-server, github, --dangerously-skip-permissions
	n := len(args)
	if n < 5 {
		t.Fatalf("args too short: %v", args)
	}
	if args[n-3] != "--mcp-server" || args[n-2] != "github" {
		t.Errorf("expected --mcp-server github before provider_args, got %q %q", args[n-3], args[n-2])
	}
	if args[n-1] != "--dangerously-skip-permissions" {
		t.Errorf("expected --dangerously-skip-permissions last, got %q", args[n-1])
	}
}

func TestBuildRunArgs_CustomMCPServers(t *testing.T) {
	t.Setenv("MY_SECRET_ENV", "my-secret-value")

	cfg := baseConfig("proj")
	cfg.Plugins.Custom = []config.MCPServer{
		{
			Name:    "internal",
			Command: "npx",
			Args:    []string{"-y", "@company/server"},
			Env:     map[string]string{"API_KEY": "MY_SECRET_ENV"},
		},
	}
	args := buildArgs(t, cfg, "", nil)

	// Check POWERCODE_MCP_SERVERS env var is present and contains expected JSON
	found := ""
	for i, a := range args {
		if a == "-e" && i+1 < len(args) && strings.HasPrefix(args[i+1], "POWERCODE_MCP_SERVERS=") {
			found = args[i+1]
			break
		}
	}
	if found == "" {
		t.Fatal("expected POWERCODE_MCP_SERVERS env var in args")
	}
	if !strings.Contains(found, `"internal"`) {
		t.Errorf("expected server name in JSON, got %q", found)
	}
	if !strings.Contains(found, `"npx"`) {
		t.Errorf("expected command in JSON, got %q", found)
	}
	if !strings.Contains(found, `"my-secret-value"`) {
		t.Errorf("expected resolved env var value in JSON, got %q", found)
	}
}

func TestBuildRunArgs_NoPlugins_NoMCPEnv(t *testing.T) {
	args := buildArgs(t, baseConfig("proj"), "", nil)
	for _, a := range args {
		if strings.Contains(a, "POWERCODE_MCP_SERVERS") {
			t.Errorf("unexpected POWERCODE_MCP_SERVERS when no custom plugins: %q", a)
		}
	}
}

func TestBuildRunArgs_PluginRegistries(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.Plugins.Registries = []config.RegistryConfig{
		{Name: "pgt-shd-ai-marketplace", Source: "github", Repo: "playgroundtech/pgt-shd-ai-marketplace"},
	}
	cfg.Plugins.EnabledPlugins = []string{"engineer@pgt-shd-ai-marketplace"}
	args := buildArgs(t, cfg, "", nil)

	found := ""
	for i, a := range args {
		if a == "-e" && i+1 < len(args) && strings.HasPrefix(args[i+1], "POWERCODE_PLUGIN_SETTINGS=") {
			found = args[i+1]
			break
		}
	}
	if found == "" {
		t.Fatal("expected POWERCODE_PLUGIN_SETTINGS env var in args")
	}
	if !strings.Contains(found, "pgt-shd-ai-marketplace") {
		t.Errorf("expected registry name in JSON, got %q", found)
	}
	if !strings.Contains(found, "playgroundtech/pgt-shd-ai-marketplace") {
		t.Errorf("expected repo in JSON, got %q", found)
	}
	if !strings.Contains(found, "engineer@pgt-shd-ai-marketplace") {
		t.Errorf("expected enabled plugin in JSON, got %q", found)
	}
}

func TestBuildRunArgs_GitHubToken(t *testing.T) {
	t.Setenv("MY_GH_TOKEN", "ghp_testtoken")

	cfg := baseConfig("proj")
	cfg.Plugins.GitHubTokenEnv = "MY_GH_TOKEN"
	args := buildArgs(t, cfg, "", nil)

	if !hasArgContaining(args, "GITHUB_TOKEN=ghp_testtoken") {
		t.Error("expected GITHUB_TOKEN env var in args")
	}
}

func TestBuildRunArgs_GitHubTokenMissing(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.Plugins.GitHubTokenEnv = "MY_GH_TOKEN" // not set in env
	args := buildArgs(t, cfg, "", nil)

	for _, a := range args {
		if strings.Contains(a, "GITHUB_TOKEN") {
			t.Errorf("unexpected GITHUB_TOKEN when env var unset: %q", a)
		}
	}
}

func TestBuildRunArgs_SSHAgentForwarded(t *testing.T) {
	t.Setenv("SSH_AUTH_SOCK", "/tmp/test-ssh-agent.sock")

	cfg := baseConfig("proj")
	cfg.Git.SSHAgent = true
	args := buildArgs(t, cfg, "", nil)

	if runtime.GOOS == "darwin" {
		// On macOS, Docker Desktop's fixed socket is used regardless of SSH_AUTH_SOCK.
		const want = "/run/host-services/ssh-auth.sock"
		if !hasArgContaining(args, want) {
			t.Errorf("expected Docker Desktop SSH socket %q in args", want)
		}
		if !hasArgContaining(args, "SSH_AUTH_SOCK="+want) {
			t.Errorf("expected SSH_AUTH_SOCK=%q", want)
		}
	} else {
		if !hasArgContaining(args, "/tmp/ssh-agent.sock") {
			t.Error("expected SSH agent socket bind mount")
		}
		if !hasArgContaining(args, "SSH_AUTH_SOCK=/tmp/ssh-agent.sock") {
			t.Error("expected SSH_AUTH_SOCK env var pointing to container socket path")
		}
	}
}

func TestBuildRunArgs_SSHAgentDisabled(t *testing.T) {
	t.Setenv("SSH_AUTH_SOCK", "/tmp/test-ssh-agent.sock")

	cfg := baseConfig("proj")
	cfg.Git.SSHAgent = false
	args := buildArgs(t, cfg, "", nil)

	for _, a := range args {
		if strings.Contains(a, "SSH_AUTH_SOCK") {
			t.Errorf("unexpected SSH_AUTH_SOCK when ssh_agent=false: %q", a)
		}
	}
}

// ─── sshAgentArgs helper tests ───────────────────────────────────────────────

func TestSSHAgentArgs_Darwin(t *testing.T) {
	sock, mount := sshAgentArgs("darwin")
	const want = "/run/host-services/ssh-auth.sock"
	if sock != want {
		t.Errorf("sock = %q, want %q", sock, want)
	}
	if mount != want+":"+want {
		t.Errorf("mount = %q, want %q", mount, want+":"+want)
	}
}

func TestSSHAgentArgs_Linux(t *testing.T) {
	t.Setenv("SSH_AUTH_SOCK", "/tmp/test-agent.sock")
	sock, mount := sshAgentArgs("linux")
	if sock != "/tmp/ssh-agent.sock" {
		t.Errorf("sock = %q, want /tmp/ssh-agent.sock", sock)
	}
	if !strings.Contains(mount, "/tmp/test-agent.sock") {
		t.Errorf("mount %q should reference host SSH_AUTH_SOCK", mount)
	}
}

func TestSSHAgentArgs_LinuxMissing(t *testing.T) {
	t.Setenv("SSH_AUTH_SOCK", "")
	sock, mount := sshAgentArgs("linux")
	if sock != "" || mount != "" {
		t.Errorf("expected empty when SSH_AUTH_SOCK unset, got sock=%q mount=%q", sock, mount)
	}
}

// ─── gpgAgentSocket helper tests ─────────────────────────────────────────────

func TestGPGAgentSocket_Darwin(t *testing.T) {
	got := gpgAgentSocket("darwin", "/home/user")
	want := filepath.Join("/home/user", ".gnupg", "S.gpg-agent.extra")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestGPGAgentSocket_Linux(t *testing.T) {
	got := gpgAgentSocket("linux", "/home/user")
	want := filepath.Join("/home/user", ".gnupg", "S.gpg-agent")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// ─── BuildRunArgs GPG forwarding tests ───────────────────────────────────────

func TestBuildRunArgs_GPGAgentForwarded(t *testing.T) {
	// Create a temp dir that mimics ~/.gnupg with a socket file.
	tmpHome := t.TempDir()
	gnupgDir := filepath.Join(tmpHome, ".gnupg")
	if err := os.MkdirAll(gnupgDir, 0700); err != nil {
		t.Fatal(err)
	}

	// Determine which socket filename this platform expects.
	sockName := "S.gpg-agent"
	if runtime.GOOS == "darwin" {
		sockName = "S.gpg-agent.extra"
	}
	sockPath := filepath.Join(gnupgDir, sockName)

	// Create a placeholder file — the production code only calls os.Stat to
	// check existence, not to verify the socket type.
	if err := os.WriteFile(sockPath, nil, 0600); err != nil {
		t.Fatalf("creating test socket placeholder: %v", err)
	}

	// Patch os.UserHomeDir by overriding via the helper directly.
	// Since gpgAgentSocket accepts home as a parameter we test it directly;
	// for BuildRunArgs we need the real home to contain the socket.
	// Use t.Setenv to redirect HOME so os.UserHomeDir returns our temp dir.
	t.Setenv("HOME", tmpHome)

	cfg := baseConfig("proj")
	cfg.Git.GPGAgent = true
	args := buildArgs(t, cfg, "", nil)

	if !hasArgContaining(args, "S.gpg-agent") {
		t.Error("expected GPG socket bind mount")
	}
	if !hasArgContaining(args, "GNUPGHOME=") {
		t.Error("expected GNUPGHOME env var")
	}
	if !hasArgContaining(args, "POWERCODE_GPG_AGENT=1") {
		t.Error("expected POWERCODE_GPG_AGENT=1 env var")
	}
}

func TestBuildRunArgs_GPGAgentDisabled(t *testing.T) {
	cfg := baseConfig("proj")
	cfg.Git.GPGAgent = false
	args := buildArgs(t, cfg, "", nil)

	for _, a := range args {
		if strings.Contains(a, "POWERCODE_GPG_AGENT") || strings.Contains(a, "GNUPGHOME") {
			t.Errorf("unexpected GPG arg when gpg_agent=false: %q", a)
		}
	}
}

func TestBuildRunArgs_GPGAgentSocketMissing(t *testing.T) {
	// Point HOME at a dir with no .gnupg — socket stat will fail, no mounts added.
	t.Setenv("HOME", t.TempDir())

	cfg := baseConfig("proj")
	cfg.Git.GPGAgent = true
	args := buildArgs(t, cfg, "", nil)

	for _, a := range args {
		if strings.Contains(a, "POWERCODE_GPG_AGENT") {
			t.Errorf("unexpected GPG arg when socket absent: %q", a)
		}
	}
}

// ─── macOS SSH agent via BuildRunArgs ────────────────────────────────────────

func TestBuildRunArgs_SSHAgentMacOS(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Docker Desktop SSH socket only applies on macOS")
	}
	cfg := baseConfig("proj")
	cfg.Git.SSHAgent = true
	args := buildArgs(t, cfg, "", nil)

	const want = "/run/host-services/ssh-auth.sock"
	if !hasArgContaining(args, want) {
		t.Errorf("expected Docker Desktop SSH socket %q in args", want)
	}
	if !hasArgContaining(args, "SSH_AUTH_SOCK="+want) {
		t.Errorf("expected SSH_AUTH_SOCK pointing to %q", want)
	}
}

func TestBuildRunArgs_AWSSessionTokenOptional(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "key")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	// session token env var not set

	cfg := baseConfig("proj")
	cfg.AWS.Enabled = true
	cfg.AWS.Backend = "bedrock"
	cfg.AWS.Region = "eu-west-1"
	cfg.AWS.AccessKeyEnv = "AWS_ACCESS_KEY_ID"
	cfg.AWS.SecretKeyEnv = "AWS_SECRET_ACCESS_KEY"
	cfg.AWS.SessionTokenEnv = "AWS_SESSION_TOKEN" // not set

	args := buildArgs(t, cfg, "", nil)

	// Should NOT have session token mount
	for _, a := range args {
		if strings.Contains(a, "/run/secrets/aws_session_token") {
			t.Error("unexpected aws_session_token mount when env var is empty")
		}
	}
}
