# Contributing

This guide covers how to build, test, and extend powercode. It assumes familiarity with Go and Docker.

## Prerequisites

- Go 1.23+
- Docker Engine 24+ with buildx
- `golangci-lint` — `brew install golangci-lint` or see [install docs](https://golangci-lint.run/usage/install/)
- `shellcheck` — `brew install shellcheck`
- `goreleaser` — `brew install goreleaser` (only needed to validate release config)

## Repository layout

```
powercode/
├── cmd/powercode/          # CLI entrypoint and cobra command wiring
│   └── build_context/      # Generated — copy of build/package/ for go:embed (gitignored)
├── internal/
│   ├── provider/           # Provider registry and presets (claude, codex, gemini, aider)
│   ├── config/             # TOML config loading, merging, and defaults
│   ├── docker/             # docker run/build/exec arg assembly and helpers
│   ├── secret/             # API key injection via temp files
│   ├── paths/              # Path resolution, mount mapping, XDG helpers
│   ├── prompt/             # Interactive prompts for name and folders
│   ├── flags/              # Tri-state bool flag type for --firewall/--rtk
│   └── version/            # Version and commit vars (set via ldflags)
├── build/package/          # Container assets — Dockerfiles, entrypoint, firewall script
└── docker-bake.hcl         # Multi-provider image build matrix
```

## Build

```bash
make build
```

This copies `build/package/` to `cmd/powercode/build_context/` (required for `go:embed`), then compiles the binary to `./bin/powercode` with version and commit ldflags.

```bash
./bin/powercode --version
```

## Test

```bash
# Unit tests (no Docker required)
make test

# Short mode — skips integration tests explicitly
go test -short ./...

# Specific package
go test -v ./internal/provider/...
```

Integration tests in `internal/docker/integration_test.go` and `internal/config/integration_test.go` require Docker and skip automatically if it's unavailable or the image hasn't been built.

To run integration tests:

```bash
make build image
go test -v -run TestIntegration ./internal/docker/...
go test -v -run TestConfigRoundtrip ./internal/config/...
```

## Lint

```bash
make lint
```

This runs `golangci-lint` with the config in `.golangci.yaml`. Shell scripts are linted separately:

```bash
shellcheck build/package/*.sh
```

## Validate release config

```bash
goreleaser check
```

## Embed strategy

`build/package/` is the canonical source for container assets. Because Go's `embed` directive requires files to be under the embedding package's directory, the Makefile copies them into `cmd/powercode/build_context/` before building. This directory is gitignored — don't edit files there directly.

If you add a new file to `build/package/`, it's automatically included in the binary on the next `make build`.

## Add a new provider

A provider is a struct registered in `internal/provider/`. Adding one takes four steps.

### 1. Create the preset file

Create `internal/provider/<name>.go`:

```go
package provider

func init() {
    Register(Provider{
        Name:      "myagent",
        Runtime:   "node",             // "node" or "python"
        Install:   "npm install -g myagent-cli@latest",
        Command:   "myagent",
        ConfigDir: "/home/node/.myagent",
        APIKeyEnv: "MYAGENT_API_KEY",
        Domains:   []string{"api.myagent.example.com"},
        RTKAgent:  "none",             // "" (default), "--codex", "--gemini", or "none"
    })
}
```

`Runtime` controls which Dockerfile is used (`Dockerfile.node` or `Dockerfile.python`). `ConfigDir` is the container path that gets mounted to the persistent data directory on the host.

### 2. Add a provider test

Add cases for the new provider to `internal/provider/provider_test.go`. At minimum, verify `Lookup("myagent")` succeeds and all required fields are set. The existing `TestAllProviders_HaveRequiredFields` test covers this automatically.

### 3. Add a bake target

Add a target to `docker-bake.hcl`:

```hcl
variable "MYAGENT_VERSION" {
  default = "latest"
}

target "myagent" {
  inherits = ["_node"]   # or "_python"
  context  = "build/package"
  args = {
    PROVIDER_NAME    = "myagent"
    PROVIDER_PACKAGE = "myagent-cli"
    PROVIDER_VERSION = MYAGENT_VERSION
    PROVIDER_COMMAND = "myagent"
    RTK_AGENT        = "none"
  }
  tags = provider_tags("myagent", TAG)
}
```

Add `"myagent"` to the `default` group's `targets` list.

### 4. Build and verify

```bash
make build
powercode build --provider myagent
docker run --rm --entrypoint sh powercode:myagent -c "which myagent && echo ok"
```

## Commit conventions

This project follows [Conventional Commits](https://www.conventionalcommits.org/):

```
feat(provider): add myagent preset
fix(firewall): handle domains with trailing dots
docs: add how-to guide for persistent data
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`.

## Pull requests

- Keep PRs focused on a single change
- All tests must pass (`make test`)
- `make lint` must be clean
- `shellcheck build/package/*.sh` must be clean
- New providers require a bake target and at least a `Lookup` test
