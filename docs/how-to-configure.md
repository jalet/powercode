# Configure a project

`powercode.toml` controls how the container is launched for a specific project. This guide covers every option and explains when to use each one.

## Config precedence

Settings are merged in this order — later sources override earlier ones:

1. **Global config** — `$XDG_CONFIG_HOME/powercode/config.toml` (default: `~/.config/powercode/config.toml`)
2. **Local config** — `./powercode.toml` in the current directory
3. **CLI flags** — `--name`, `--provider`, `--firewall`, etc.

Use the global config for defaults that apply across all projects (e.g., your preferred provider). Use local configs for project-specific overrides.

## Create a config

```bash
cd ~/projects/myapp
powercode init
```

This creates `powercode.toml` pre-filled with defaults. Edit it to suit your project.

## Full reference

```toml
# Project name — used as the container name and the persistent data key.
# Defaults to prompting if not set.
name = "myapp"

# AI provider to run. One of: claude, codex, gemini, aider.
# Default: "claude"
provider = "claude"

# Folders to mount inside the container. Paths can be relative or absolute.
# Each folder appears at /workspace/<basename> inside the container.
# Default: prompts interactively if not set.
folders = [".", "../shared-lib"]

# Docker image to use.
# Default: "powercode:latest"
image = "powercode:latest"

# Name of the environment variable that holds the API key.
# powercode reads this variable from the host and injects it as a secret file.
# Default: depends on provider (e.g., ANTHROPIC_API_KEY for claude)
api_key_env = "ANTHROPIC_API_KEY"

# Re-install the latest provider package each time the container starts.
# Adds ~10-30s to startup. Useful if you want the latest Claude Code version
# without rebuilding the image.
# Default: false
auto_update = false

[firewall]
# Restrict outbound traffic to a per-provider domain whitelist.
# Default: true
enabled = true

# Additional domains to allow through the firewall.
# Use this when your project needs to reach package registries or APIs
# that aren't in the default whitelist.
extra_domains = ["pypi.org", "files.pythonhosted.org"]

[rtk]
# Enable RTK coding hooks (pre/post-edit callbacks for the provider).
# Default: true
enabled = true

[aws]
# Run the agent against AWS Bedrock instead of the Anthropic API.
# See: docs/how-to-aws-bedrock.md for details.
# enabled = true
# backend = "bedrock"
# region = "eu-west-1"
# sso_profile = "my-profile"

[plugins]
# Public marketplace plugins (claude only) — enabled by name on every run.
# marketplace = ["github", "brave-search"]

# Private Claude Code plugin marketplace — registered in extraKnownMarketplaces.
# [[plugins.registries]]
# name   = "my-marketplace"
# source = "github"
# repo   = "org/repo"

# Plugins to auto-enable from registered marketplaces.
# enabled_plugins = ["engineer@my-marketplace"]

# GitHub token for private registry background updates (env var name, not value).
# github_token_env = "GITHUB_TOKEN"

# Custom / private MCP servers — merged into ~/.claude/settings.json at startup.
# [[plugins.custom]]
# name    = "internal-tool"
# command = "npx"
# args    = ["-y", "@company/internal-mcp"]
# [plugins.custom.env]
# INTERNAL_API_KEY = "INTERNAL_API_KEY_ENV"  # container var = host env var name
```

## Common patterns

### Mount multiple folders

```toml
folders = ["./src", "./tests", "../shared-lib"]
```

Each folder is mounted at `/workspace/<basename>`. If two folders share the same basename, the second gets a numeric suffix: `/workspace/src` and `/workspace/src_1`.

### Use a custom API key variable

If your key is stored under a non-default name:

```toml
api_key_env = "MY_CLAUDE_KEY"
```

powercode reads `$MY_CLAUDE_KEY` from the host environment.

### Apply a default provider globally

Add to `~/.config/powercode/config.toml`:

```toml
provider = "codex"
api_key_env = "OPENAI_API_KEY"
```

All projects without a local `provider` setting inherit this.

### Override per-session without editing the file

```bash
powercode run --provider gemini --firewall=false
```

Flags take precedence over both config files.

## Troubleshooting

**`powercode run` prompts for a name even though it's in the config**

The config file isn't being found. Verify you're running from the directory containing `powercode.toml`, or that the global config path is correct:

```bash
cat ~/.config/powercode/config.toml
```

**Changes to `powercode.toml` aren't taking effect**

A CLI flag is overriding the file. Check whether you have a shell alias or script passing flags you didn't intend.
