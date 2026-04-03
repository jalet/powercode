# Manage persistent data

Containers are ephemeral — they're removed when you exit (`--rm`). powercode keeps provider config, credentials cache, and shell history on the host so they survive across sessions.

## Where data is stored

All persistent data lives under:

```
$XDG_DATA_HOME/powercode/<project-name>/
```

The default when `XDG_DATA_HOME` is not set:

```
~/.local/share/powercode/<project-name>/
```

For a project named `myapp` with the claude provider:

```
~/.local/share/powercode/myapp/
├── npm-global/           # Installed npm packages (claude, codex, gemini)
│   └── bin/
│       └── claude        # The provider binary, persisted across runs
├── history/
│   └── .bash_history     # Shell history from inside the container
└── <provider-configdir>/ # e.g., .claude/ for claude provider
    └── settings.json
    └── ...               # Credentials cache, conversation history
```

For Python providers (aider), `npm-global/` is replaced with `.local/`.

## Volume mounts

powercode mounts three host directories into each container:

| Host path | Container path | Purpose |
|-----------|----------------|---------|
| `~/.local/share/powercode/<name>/npm-global` | `/usr/local/share/npm-global` | npm global packages |
| `~/.local/share/powercode/<name>/history` | `/commandhistory` | shell history |
| `~/.local/share/powercode/<name>` | provider's config dir (e.g., `/home/node/.claude`) | provider config and cache |

## Volume seeding

The provider binary is installed in the Docker image at build time. On first run, if `npm-global` is empty (a fresh persistent volume), the entrypoint copies the pre-installed packages from the image seed into the volume:

```
/usr/local/share/npm-global-seed → /usr/local/share/npm-global
```

This makes first-run startup fast — no network install is needed. Subsequent runs skip the seed copy and use the existing volume contents.

## Reset a project's data

To start fresh for a project, remove its data directory:

```bash
rm -rf ~/.local/share/powercode/myapp
```

The next run re-seeds from the image. Any Claude Code config, conversation history, and credentials cache are lost.

To reset only the shell history:

```bash
rm ~/.local/share/powercode/myapp/history/.bash_history
```

## Reset the provider packages only

If you want to reinstall the provider from scratch without losing config:

```bash
rm -rf ~/.local/share/powercode/myapp/npm-global
```

The next run re-seeds from the image.

## Update the provider package

To update the provider to the latest version without rebuilding the image:

```bash
powercode update myapp
```

This runs `npm update -g` (Node providers) or `pip install --upgrade` (Python providers) against the project's persistent npm-global volume.

To update automatically on every container start:

```toml
# powercode.toml
auto_update = true
```

> **Note:** `auto_update = true` adds 10–30 seconds to every startup depending on network speed. Use `powercode update` manually to control when updates happen.

## Use XDG_DATA_HOME to change the storage location

If you want persistent data somewhere other than `~/.local/share`:

```bash
export XDG_DATA_HOME=/data/powercode-volumes
powercode run
```

Data is then stored at `/data/powercode-volumes/powercode/<project-name>/`. Set this in your shell profile to make it permanent.

## Inspect what's in a persistent volume

You can read the data directly from the host — it's plain files on disk:

```bash
ls ~/.local/share/powercode/myapp/
cat ~/.local/share/powercode/myapp/.claude/settings.json
```
