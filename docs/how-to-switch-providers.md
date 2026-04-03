# Switch providers

powercode supports four AI coding agents. This guide covers switching between them and building the image for a different provider.

## Providers at a glance

| Provider | Agent          | Runtime | API key env         | Default image tag |
|----------|----------------|---------|---------------------|-------------------|
| `claude` | Claude Code    | Node.js | `ANTHROPIC_API_KEY` | `powercode:latest` |
| `codex`  | OpenAI Codex   | Node.js | `OPENAI_API_KEY`    | `powercode:codex`  |
| `gemini` | Gemini CLI     | Node.js | `GEMINI_API_KEY`    | `powercode:gemini` |
| `aider`  | Aider          | Python  | `OPENAI_API_KEY`    | `powercode:aider`  |

## Build the image for a non-default provider

The default `powercode build` builds the claude image. For other providers, pass `--provider`:

```bash
powercode build --provider codex
powercode build --provider gemini
powercode build --provider aider
```

Each provider gets its own image tag. Verify:

```bash
docker images powercode
```

```
REPOSITORY   TAG       IMAGE ID       CREATED        SIZE
powercode    latest    a1b2c3d4e5f6   5 minutes ago  1.2GB
powercode    codex     b2c3d4e5f6a7   2 minutes ago  1.1GB
```

## Switch for a single session

Use the `--provider` flag without changing your config:

```bash
powercode run --provider codex
```

Set the correct API key first:

```bash
export OPENAI_API_KEY=sk-...
powercode run --provider codex
```

powercode reads the default key variable for the provider (`OPENAI_API_KEY` for codex) unless you override it with `api_key_env` in your config.

## Switch permanently for a project

Edit `powercode.toml`:

```toml
provider = "gemini"
api_key_env = "GEMINI_API_KEY"
```

Then run:

```bash
export GEMINI_API_KEY=...
powercode run
```

## Switch your global default

To change the default provider for all projects, edit `~/.config/powercode/config.toml`:

```toml
provider = "codex"
api_key_env = "OPENAI_API_KEY"
```

Projects with a local `provider` setting override this.

## Image selection

powercode uses the image specified in config (default: `powercode:latest`). When switching providers you need to point to the correct image:

```toml
provider = "aider"
image = "powercode:aider"
api_key_env = "OPENAI_API_KEY"
```

Or with a flag:

```bash
powercode run --provider aider --image powercode:aider
```

## Persistent data per provider

Each project keeps its persistent data separate by project name, not by provider. If you switch providers for the same project, the previous provider's config directory stays on disk — it doesn't interfere with the new one.

## Troubleshooting

**`powercode run` exits immediately with "image not found"**

The image for that provider hasn't been built. Run `powercode build --provider <name>` first.

**Claude Code starts but rejects the API key**

You've switched to a provider but the wrong key variable is set. Check which env var the provider expects in the table above, and verify with `echo $VARIABLE_NAME`.
