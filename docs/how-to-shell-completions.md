# Shell completions for powercode

powercode includes built-in completion scripts for bash, zsh, and fish. They enable tab-completion of commands, subcommands, and flags in your shell.

## Bash

Generate and source the completion script:

```bash
source <(powercode completion bash)
```

To make it persistent, add it to your `~/.bashrc`:

```bash
echo 'source <(powercode completion bash)' >> ~/.bashrc
```

Then reload your shell:

```bash
source ~/.bashrc
```

## Zsh

Add the completion script to your `~/.zshrc`:

```bash
echo 'source <(powercode completion zsh)' >> ~/.zshrc
```

Reload your shell:

```bash
source ~/.zshrc
```

## Fish

Pipe the completion script directly into your shell:

```bash
powercode completion fish | source
```

To make it persistent, save it to the Fish completion directory:

```bash
powercode completion fish > ~/.config/fish/completions/powercode.fish
```

Fish will automatically load completions from this directory on startup.

## Verify

After installing completions, test them by typing:

```bash
powercode <TAB>
```

You should see a list of available commands:

```
build     -- Build the provider Docker image
completion -- Generate shell completion scripts
init      -- Create `powercode.toml` in current dir
ps        -- List running powercode containers
run       -- Launch an agent container
shell     -- Open a shell in a running powercode container
stats     -- Show RTK token-saving statistics for the current project
stop      -- Stop a running powercode container
update    -- Update the provider package in a project's persistent volume
```

## Completion features

The completion scripts support:

- **Subcommand names** — `powercode run`, `powercode build`, etc.
- **Subcommand flags** — `-n`, `--name`, `--firewall`, etc.
- **Flag values** — options for `--provider`, firewall settings, etc.
- **Help text** — descriptions for each command and flag
