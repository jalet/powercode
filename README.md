# powercode

Run AI coding agents (Claude Code, Codex, Gemini, Aider) inside isolated Docker containers. Only the folders you explicitly choose are mounted — host secrets, environment variables, and config files are never exposed to the container.

## Features

- **Isolated containers** — each project gets its own container with only selected folders mounted
- **Network firewall** — iptables default-deny with per-provider domain whitelists
- **Secret injection** — API keys mounted as read-only temp files, never passed as env vars
- **Persistent config** — provider settings and history stored in XDG data dir, survives container restarts
- **Multi-provider** — Claude Code, OpenAI Codex, Google Gemini CLI, Aider
- **Interactive prompts** — guided setup when config is missing

## Install

### From source

```bash
git clone https://github.com/jalet/powercode
cd powercode
make build
sudo mv bin/powercode /usr/local/bin/
```

### Prerequisites

- Go 1.23+
- Docker Engine (with buildx)
- `docker` in PATH

## Quick Start

```bash
# 1. Initialize a project config
cd ~/myproject
powercode init

# 2. Set your API key
export ANTHROPIC_API_KEY=sk-ant-...

# 3. Launch
powercode run
```

## Usage

### `powercode run`

Launch an AI coding agent container.

```bash
# Use settings from powercode.toml
powercode run

# Override provider
powercode run --provider codex

# Specify name and folder explicitly
powercode run -n myapp -f ./src -f ./tests

# Disable firewall (for debugging)
powercode run --firewall=false
```

**Flags:**

| Flag | Short | Description |
|------|-------|-------------|
| `--name` | `-n` | Project name |
| `--folder` | `-f` | Folder to mount (repeatable) |
| `--image` | `-i` | Docker image to use |
| `--provider` | `-p` | AI provider: claude, codex, gemini, aider |
| `--api-key` | | API key (overrides env var) |
| `--firewall` | | Enable/disable network firewall (true/false) |
| `--rtk` | | Enable/disable RTK hooks (true/false) |

### `powercode build`

Build the Docker image for a provider.

```bash
powercode build
powercode build --no-cache
powercode build --provider aider
```

### `powercode init`

Create a `powercode.toml` config file in the current directory.

```bash
cd ~/myproject
powercode init
```

### `powercode ps`

List running powercode containers.

```bash
powercode ps
```

### `powercode stop`

Stop a running container.

```bash
powercode stop myproject
```

### `powercode shell`

Open a bash shell in a running container.

```bash
powercode shell myproject
```

### `powercode update`

Update the provider package in a project's persistent volume.

```bash
powercode update myproject
```

## Configuration

powercode merges configuration from multiple sources (later overrides earlier):

1. Global config: `$XDG_CONFIG_HOME/powercode/config.toml` (default: `~/.config/powercode/config.toml`)
2. Local config: `./powercode.toml`
3. Command-line flags

### Full `powercode.toml` reference

```toml
# Project name (used as container name and persistent data key)
name = "myproject"

# AI provider: claude (default), codex, gemini, aider
provider = "claude"

# Folders to mount inside the container (relative or absolute paths)
folders = ["."]

# Docker image to use (default: powercode:latest)
# image = "powercode:latest"

# Environment variable name containing the API key
# api_key_env = "ANTHROPIC_API_KEY"

# Auto-update the provider package on each container start (default: false)
auto_update = false

[firewall]
# Enable the iptables network firewall (default: true)
enabled = true

# Additional domains to whitelist (comma-separated)
# extra_domains = ["pypi.org", "files.pythonhosted.org"]

[rtk]
# Enable RTK coding hooks (default: true)
enabled = true
```

## Authentication

powercode supports three ways to provide an API key:

**1. Environment variable (recommended)**
```bash
export ANTHROPIC_API_KEY=sk-ant-...
powercode run
```

**2. Config file (specify variable name)**
```toml
# powercode.toml
api_key_env = "MY_CUSTOM_KEY_VAR"
```

**3. Flag (for scripting)**
```bash
powercode run --api-key sk-ant-...
```

In all cases, the key is written to a temporary file (chmod 0600) and mounted read-only into the container. It is never passed as a plain `-e` env var to `docker run`.

If no key is provided, the provider's interactive login flow is used.

## Security Model

### Container isolation

- Only explicitly chosen folders are mounted at `/workspace/<basename>`
- Host `$HOME`, `~/.ssh`, `~/.aws`, and all env vars are excluded
- Container runs as a non-root user (`node` or `coder`)

### Network firewall

When enabled (default), the container's outgoing traffic is restricted to:

- Provider API endpoints (e.g., `api.anthropic.com`)
- npm registry, GitHub, crates.io (for package installs)
- Any `extra_domains` you configure

All other outbound connections are rejected with `ICMP port unreachable`.

### Persistent data

Provider config, credentials cache, and shell history are stored in:
```
$XDG_DATA_HOME/powercode/<project-name>/
├── npm-global/     # Node.js global packages (node providers)
├── history/        # Shell history
└── <configdir>/    # Provider config (e.g., ~/.claude)
```

This data survives container restarts and is never deleted by powercode.

## Multi-Provider Support

| Provider | Command | Runtime | API Key Env       | Notes          |
|----------|---------|---------|-------------------|----------------|
| claude   | claude  | Node.js | ANTHROPIC_API_KEY | Default        |
| codex    | codex   | Node.js | OPENAI_API_KEY    | OpenAI Codex   |
| gemini   | gemini  | Node.js | GEMINI_API_KEY    | Google Gemini  |
| aider    | aider   | Python  | OPENAI_API_KEY    | Multi-model    |

Switch providers with:
```bash
# In powercode.toml
provider = "codex"

# Or via flag
powercode run --provider gemini
```

## Project Layout

```
powercode/
├── cmd/powercode/          # CLI entrypoint
├── internal/
│   ├── provider/           # Provider registry and presets
│   ├── config/             # Config loading, merging, init
│   ├── docker/             # Docker build/run/exec helpers
│   ├── secret/             # API key secret file injection
│   ├── paths/              # Path resolution and mount mapping
│   ├── prompt/             # Interactive prompts
│   ├── flags/              # Tri-state bool flag type
│   └── version/            # Version and commit variables
├── build/package/          # Dockerfiles, entrypoint, firewall
└── docker-bake.hcl         # Multi-provider image build matrix
```

## Development

```bash
# Build binary (also copies build/package → cmd/powercode/build_context)
make build

# Build Docker image
make image

# Run all tests
make test

# Lint
make lint

# Clean
make clean
```

### Running tests

```bash
# Unit tests only (fast)
go test -short ./...

# All tests including integration (requires Docker)
go test -v -race ./...
```

## License

MIT — see [LICENSE](LICENSE)
