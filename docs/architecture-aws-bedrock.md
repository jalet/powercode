# AWS Bedrock Integration — Architecture & Implementation

This document describes the internal architecture of powercode's AWS Bedrock support, for contributors and maintainers.

## Overview

The AWS Bedrock integration allows users to configure powercode to route all AI provider requests through AWS Bedrock instead of directly calling the Anthropic API. The implementation spans three layers:

1. **Configuration** — parsing and merging AWS settings from `powercode.toml`
2. **Secrets management** — secure mounting of AWS credentials into the container
3. **Docker orchestration** — building docker run arguments with AWS auth and firewall domains

## Configuration layer

### Files

- `internal/config/config.go` — `AWSConfig` struct and merge logic
- `internal/config/init.go` — template generation with AWS examples
- `internal/config/config_test.go` — config loading and merging tests

### Design

The `AWSConfig` struct holds:

```go
type AWSConfig struct {
    Enabled         bool   // Feature flag
    Backend         string // "bedrock" (future: other backends)
    Region          string // "eu-west-1", "us-east-1", etc.
    
    // Static credentials (env var names, not values)
    AccessKeyEnv    string
    SecretKeyEnv    string
    SessionTokenEnv string
    
    // SSO authentication
    SSOProfile      string
    
    // Cross-account role assumption
    RoleARN         string
    RoleSessionName string
}
```

**Key design decisions:**

- **Enabled as bool, not `*bool`**: Unlike firewall/RTK which use `*bool` (allowing nullable booleans for 3-state logic), AWS.Enabled is a simple bool because "disabled" is the sensible default.
- **Credential env var names, not values**: Config stores `access_key_env = "AWS_ACCESS_KEY_ID"`, not the actual key. powercode reads the variable name from the config, then retrieves its value at runtime from the host environment. This prevents credentials from ever being written to disk in the config file.
- **Merge applies overrides per-field**: Each string field is merged independently. This allows local configs to override individual fields (e.g., just the region) without replacing the entire AWS section.

### Merge semantics

The `Merge(dst, src)` function applies field-by-field overrides:

```go
if src.AWS.Enabled {
    dst.AWS.Enabled = true  // Only true enables; false doesn't disable
}
if src.AWS.Backend != "" {
    dst.AWS.Backend = src.AWS.Backend  // Override if non-empty
}
// ... repeat for all string fields
```

This matches powercode's precedence: global config → local config → CLI flags. A local config can selectively override fields.

## Secrets management layer

### Files

- `internal/secret/secret.go` — `Mount()` and `MountNamed()` functions
- `internal/secret/secret_test.go` — secret mounting tests

### Design

The `MountNamed()` function securely mounts a named secret:

```go
func MountNamed(value, name string, args *[]string) (cleanup func(), err error)
```

**Process:**

1. Check if value is empty → return no-op cleanup
2. Create a temporary file with `os.CreateTemp("", "powercode-secret-<name>-*")`
3. Chmod to 0600 (read/write owner only)
4. Write the secret value to the file
5. Append Docker volume mount `-v /tmp/secret::/run/secrets/<name>:ro` to args
6. Append Docker env var `-e POWERCODE_SECRET_<NAME>=/run/secrets/<name>` to args
7. Return a cleanup function that removes the temp file

**Key properties:**

- **Temp files are cleaned up**: The returned cleanup function is deferred in the caller, ensuring the file is removed when the docker run exits.
- **Permissions are 0600**: Only the owner can read the secret file. The file is created in the default temp directory (usually `/tmp`).
- **Container path is read-only**: The volume mount includes `:ro` to prevent the container from modifying the secret.
- **No env var leakage**: The actual secret value is never passed as a Docker env var (which would be visible in `docker inspect`). Instead, we mount a file and set the env var to the mount path.
- **Environment variable names are deterministic**: `POWERCODE_SECRET_<UPPER(name)>` makes it easy for the container startup script to read the mount path.

**Example:**

```go
cleanup, err := MountNamed(accessKey, "aws_access_key_id", &args)
defer cleanup()

// args now includes:
// "-v", "/tmp/powercode-secret-aws_access_key_id-abc123:/run/secrets/aws_access_key_id:ro"
// "-e", "POWERCODE_SECRET_AWS_ACCESS_KEY_ID=/run/secrets/aws_access_key_id"
```

### Combined cleanup

Because AWS auth can require up to 3 secret mounts (access key, secret key, session token), `BuildRunArgs` collects all cleanup functions into a slice and returns a combined cleanup:

```go
var cleanups []func()
cleanups = append(cleanups, apiKeyCleanup)
cleanups = append(cleanups, accessKeyCleanup, secretKeyCleanup, sessionTokenCleanup...)

combinedCleanup := func() {
    for _, c := range cleanups {
        c()
    }
}
return args, combinedCleanup, nil
```

This ensures all temp files are removed regardless of which secrets were mounted.

## Docker orchestration layer

### Files

- `internal/docker/run.go` — `BuildRunArgs()` and `PrintSummary()`
- `internal/docker/docker_test.go` — docker argument building tests

### Design

The `BuildRunArgs()` function builds the complete `docker run` argument list. The AWS integration adds:

**1. AWS configuration env vars:**

```bash
-e POWERCODE_AWS_BACKEND=bedrock
-e POWERCODE_AWS_REGION=eu-west-1
```

These are used by the entrypoint script to configure the container environment.

**2. AWS authentication (one of two paths):**

**SSO path:**
```bash
-v /home/user/.aws/config:/home/node/.aws/config:ro
-v /home/user/.aws/sso:/home/node/.aws/sso:ro
-e AWS_PROFILE=my-profile
```

Mounts the host's AWS config and SSO token cache. The AWS SDK reads `AWS_PROFILE` and uses these files to authenticate.

**Static credentials path:**
```bash
# (secret mounts generated via MountNamed)
-v /tmp/powercode-secret-aws_access_key_id-abc:/run/secrets/aws_access_key_id:ro
-v /tmp/powercode-secret-aws_secret_key-def:/run/secrets/aws_secret_key:ro
-v /tmp/powercode-secret-aws_session_token-ghi:/run/secrets/aws_session_token:ro
-e POWERCODE_SECRET_AWS_ACCESS_KEY_ID=/run/secrets/aws_access_key_id
-e POWERCODE_SECRET_AWS_SECRET_KEY=/run/secrets/aws_secret_key
-e POWERCODE_SECRET_AWS_SESSION_TOKEN=/run/secrets/aws_session_token
```

The entrypoint script reads these files and exports them as proper AWS env vars.

**3. Firewall domain whitelisting:**

AWS Bedrock requires access to multiple AWS service endpoints. Rather than hardcoding these into the firewall script, we dynamically add them to `POWERCODE_EXTRA_DOMAINS`:

```bash
-e POWERCODE_EXTRA_DOMAINS=bedrock-runtime.eu-west-1.amazonaws.com,bedrock.eu-west-1.amazonaws.com,sts.eu-west-1.amazonaws.com,sts.amazonaws.com,...
```

The firewall init script parses this and adds the domains to its ipset allowlist. This design allows AWS (or any other integration) to require specific domains without modifying the firewall script.

**Domain list:**

```go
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
```

Each domain serves a purpose:
- `bedrock-runtime`: Model invocation API
- `bedrock`: Bedrock service APIs (model listing, etc.)
- `sts`: Security Token Service (for role assumption)
- `portal.sso`, `oidc`: SSO authentication (SSO-only)
- `signin.aws.amazon.com`: AWS sign-in (SSO-only)

### PrintSummary

The `PrintSummary()` function now displays AWS configuration:

```
  aws        bedrock (eu-west-1)
  aws auth   SSO profile "my-profile"
```

or

```
  aws        bedrock (eu-west-1)
  aws auth   static credentials
```

## Container startup layer

### Files

- `build/package/entrypoint.sh` — container initialization script

### Design

The entrypoint script runs early in the container startup, after the API key is loaded. It checks for AWS environment variables and:

1. **Sets flag for provider**: Exports `CLAUDE_CODE_USE_BEDROCK=1` to signal that Bedrock should be used
2. **Sets region**: Exports `AWS_REGION` from `POWERCODE_AWS_REGION`
3. **Loads static credentials** (if present):
   ```bash
   if [ -f /run/secrets/aws_access_key_id ]; then
       export AWS_ACCESS_KEY_ID=$(cat /run/secrets/aws_access_key_id)
   fi
   ```
4. **SSO is transparent**: No action needed; the AWS SDK reads `AWS_PROFILE` and mounted config files automatically

The script logs `"☁  AWS Bedrock enabled (eu-west-1)"` to confirm setup.

**Key design points:**

- **Conditional loading**: Credentials are only loaded if files exist, allowing for graceful fallback or mixing of auth methods
- **Session token is optional**: If `aws_session_token` is missing, the script skips it (likely not present for long-lived credentials)
- **No credential logging**: The script never echoes credential values, only log messages indicating Bedrock is enabled

## Testing strategy

### Unit tests

**config_test.go:**
- `TestMerge_AWS_Enabled`: Boolean override behavior
- `TestMerge_AWS_Fields`: Per-field string merging
- `TestMerge_AWSDisabled_Survives`: Existing config preserved when src is empty
- `TestLoad_WithAWSSection`: TOML parsing
- `TestLoad_WithoutAWSSection`: Defaults for missing section

**secret_test.go:**
- `TestMountNamed_WithValue`: File creation, permissions, env var
- `TestMountNamed_Empty`: No-op behavior
- `TestMountNamed_MultipleSecrets`: Three concurrent mounts

**docker_test.go:**
- `TestBuildRunArgs_AWSDisabled`: No AWS args when disabled
- `TestBuildRunArgs_AWSStatic`: Secret mounts + domains
- `TestBuildRunArgs_AWSSSO`: Config/sso mounts + SSO domains
- `TestBuildRunArgs_AWSFirewallDomains_Static`: Region-specific static domains
- `TestBuildRunArgs_AWSSessionTokenOptional`: Session token omitted when empty

### Integration test ideas (manual)

1. **End-to-end with SSO**: Configure powercode with SSO profile, verify credentials work
2. **End-to-end with static creds**: Export AWS credentials, verify secret files are mounted correctly
3. **Firewall domain resolution**: Verify Bedrock domains are whitelisted
4. **docker inspect verification**: Run container and confirm credentials are not in env vars
5. **Cross-region**: Test multiple regions to ensure domain interpolation works

## Future enhancements

- **Support additional backends**: The `Backend` field supports extensibility; future backends (GCP Vertex AI, Azure OpenAI, etc.) can follow the same pattern
- **Role chaining at startup**: Currently role assumption relies on the AWS SDK; we could pre-assume roles and use temporary credentials
- **Cached STS tokens**: For frequent runs, cache STS tokens locally to reduce authentication latency
- **Config validation**: Add a `--validate` mode to check AWS permissions early
- **Metrics & logging**: Add optional CloudWatch logging for audit trails

## Security model

**Threat model:**

1. **Credential exposure** — prevented by:
   - Using temp files (mode 0600) instead of env vars
   - Removing temp files in cleanup
   - Never logging credential values
   - Only mounting files within the container, not exposing to host

2. **Unauthorized Bedrock access** — prevented by:
   - IAM authentication (user is responsible for proper role/permission setup)
   - MFA support via SSO (corporate-controlled)
   - Assuming roles with minimal permissions

3. **Data exfiltration** — prevented by:
   - Firewall restricting outbound connections to AWS only
   - Read-only mounts for config files (users can't modify AWS config)

4. **Privilege escalation** — not applicable; container runs as non-root

## Maintenance notes

- **Test before merging**: Always run `go test -v -race ./...` to catch race conditions
- **Update docs when config changes**: Users rely on examples in `powercode.toml` template
- **Keep domain lists current**: AWS may add new service endpoints; monitor AWS documentation
- **Consider backwards compatibility**: The `AWSConfig` struct is part of the public config format; changes must support existing configs
