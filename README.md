# powercode

Run AI coding agents (Claude Code, Codex, Gemini, Aider) inside isolated Docker containers. Only the folders you choose are mounted — host secrets, env vars, and config files are never exposed.

## Install

```bash
git clone https://github.com/jalet/powercode
cd powercode
make build
sudo mv bin/powercode /usr/local/bin/
```

**Prerequisites:** Go 1.23+, Docker Engine with buildx.

## Quick start

```bash
cd ~/myproject
powercode init
export ANTHROPIC_API_KEY=sk-ant-...
powercode run
```

## Providers

| Provider | Command | Runtime | API key env        |
|----------|---------|---------|---------------------|
| claude   | claude  | Node.js | `ANTHROPIC_API_KEY` |
| codex    | codex   | Node.js | `OPENAI_API_KEY`    |
| gemini   | gemini  | Node.js | `GEMINI_API_KEY`    |
| aider    | aider   | Python  | `OPENAI_API_KEY`    |

## Commands

| Command                         | Description                              |
|---------------------------------|------------------------------------------|
| `powercode run`                 | Launch an agent container                |
| `powercode build`               | Build the provider Docker image          |
| `powercode init`                | Create `powercode.toml` in current dir   |
| `powercode completion [bash\|zsh\|fish]` | Generate shell completion scripts |
| `powercode ps`                  | List running containers                  |
| `powercode stop <name>`         | Stop a container                         |
| `powercode shell <name>`        | Open a bash shell in a container         |
| `powercode update <name>`       | Update the provider package              |

## Documentation

- **[Getting started](docs/tutorial-getting-started.md)** — step-by-step from install to your first session
- **[Configure a project](docs/how-to-configure.md)** — `powercode.toml` reference and config precedence
- **[Shell completions](docs/how-to-shell-completions.md)** — enable bash, zsh, or fish completions
- **[Switch providers](docs/how-to-switch-providers.md)** — use Codex, Gemini, or Aider instead of Claude
- **[Use AWS Bedrock](docs/how-to-aws-bedrock.md)** — run agents against AWS Bedrock instead of the Anthropic API ([quick reference](docs/QUICKREF_AWS_BEDROCK.md), [technical overview](docs/architecture-aws-bedrock.md), [index](docs/INDEX_AWS_BEDROCK.md))
- **[Manage the firewall](docs/how-to-firewall.md)** — whitelist extra domains or disable the firewall
- **[Persistent data](docs/how-to-persistent-data.md)** — where config and history are stored
- **[Contributing](docs/contributing.md)** — build, test, and add a new provider

## License

MIT — see [LICENSE](LICENSE)
