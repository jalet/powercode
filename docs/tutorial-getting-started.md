# Getting started with powercode

By the end of this tutorial you'll have Claude Code running inside an isolated Docker container, with only your project folder mounted and a network firewall restricting outbound traffic to Anthropic's API.

## Prerequisites

- Docker Engine 24+ with the buildx plugin (`docker buildx version` to verify)
- Go 1.23+ (only needed if building from source)
- An Anthropic API key — get one at [console.anthropic.com](https://console.anthropic.com)

## 1. Install powercode

Clone the repository and build the binary:

```bash
git clone https://github.com/jalet/powercode
cd powercode
make build
sudo mv bin/powercode /usr/local/bin/
```

Verify the install:

```bash
powercode --version
```

```
powercode version dev
```

## 2. Build the Docker image

powercode ships the container build context inside the binary. Build the default image (Claude Code on Node.js 20):

```bash
powercode build
```

This runs a multi-stage Docker build — it compiles RTK from source and installs `@anthropic-ai/claude-code`. Expect it to take 3–5 minutes on first run.

Verify the image exists:

```bash
docker images powercode
```

```
REPOSITORY   TAG       IMAGE ID       CREATED         SIZE
powercode    latest    a1b2c3d4e5f6   2 minutes ago   1.2GB
```

## 3. Initialize a project

Go to the directory you want to work in:

```bash
cd ~/projects/myapp
powercode init
```

```
Created powercode.toml
```

Open `powercode.toml`. It looks like this:

```toml
name = "myapp"
provider = "claude"
folders = ["."]
auto_update = false

[firewall]
enabled = true

[rtk]
enabled = true
```

The `folders` field lists the paths mounted inside the container. The default `.` mounts your current directory at `/workspace/myapp`.

## 4. Set your API key

```bash
export ANTHROPIC_API_KEY=sk-ant-...
```

powercode writes this to a temporary file (permissions 0600) and mounts it read-only into the container. It never appears in `docker inspect` or process lists.

## 5. Launch

```bash
powercode run
```

You'll see a launch summary, then the Claude Code prompt:

```
  powercode — launching container
  ─────────────────────────────────
  project     myapp
  provider    claude
  image       powercode:latest
  container   powercode-myapp
  firewall    true
  rtk         true
  api key     set (via secret file)
  mount       /home/you/projects/myapp → /workspace/myapp

╭──────────────────────────────────────────╮
│ ✻ Welcome to Claude Code!                │
╰──────────────────────────────────────────╯
>
```

Claude Code is running. Your project is at `/workspace/myapp` inside the container. The host filesystem outside that path is not accessible.

## 6. Verify isolation

From inside the Claude Code session, you can confirm what's mounted:

```
> run: ls /workspace
myapp
> run: ls /home
node
```

Your host `$HOME` is not visible. Only `/workspace/myapp` exists.

Press `Ctrl+D` or type `/exit` to end the session. The container is removed automatically (`--rm`).

## What's persisted

Your Claude Code config and shell history survive the session — they're stored on the host at:

```
~/.local/share/powercode/myapp/
```

The next time you run `powercode run`, Claude Code picks up where you left off.

## Next steps

- [Configure a project](how-to-configure.md) — adjust firewall domains, auto-update, and more
- [Shell completions](how-to-shell-completions.md) — enable tab-completion in bash, zsh, or fish
- [Switch providers](how-to-switch-providers.md) — use Codex, Gemini, or Aider instead
- [Manage the firewall](how-to-firewall.md) — whitelist domains for your dependencies
