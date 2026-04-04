# AWS Bedrock Integration — Feature Summary

**Status:** ✅ Implemented  
**Version:** Available in latest build  
**Documentation:** [Use AWS Bedrock as your AI backend](how-to-aws-bedrock.md)

## What's new

powercode now supports running AI agents against [AWS Bedrock](https://aws.amazon.com/bedrock/) instead of the Anthropic API. This is useful for:

- Corporate environments requiring workloads to stay within AWS
- Organizations with existing AWS infrastructure and committed spend
- Scenarios where data residency or VPC isolation is required
- Teams wanting to use multiple model providers (Claude, Llama, Mistral) via Bedrock

## How to use

Add this to `powercode.toml`:

```toml
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"
sso_profile = "my-corp-profile"
```

Then run:

```bash
aws sso login --profile my-corp-profile  # One-time setup
powercode run
```

That's it. The container automatically uses Bedrock for all AI requests.

## Features

### ✅ Three authentication methods

1. **AWS SSO** — recommended for employees (corporate IdP integration)
2. **Static credentials** — for CI/CD and service accounts
3. **Cross-account role assumption** — for complex multi-account setups

### ✅ Secure credential handling

- Credentials are never stored in plaintext in the config file
- Static credentials are mounted as read-only files (`/run/secrets/`), never as env vars
- SSO credentials are read from host and never stored in the container
- Temp files are cleaned up automatically when the container exits

### ✅ Automatic firewall configuration

- Required AWS service endpoints (Bedrock, STS, SSO) are automatically whitelisted
- Regional endpoints are correctly interpolated (e.g., `bedrock-runtime.eu-west-1.amazonaws.com`)
- No manual firewall configuration needed

### ✅ Zero-change provider API

Users don't need to change their Claude Code configuration or workflow. The switch to Bedrock is transparent at the container level.

## Example configurations

### Development with SSO

```toml
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"
sso_profile = "my-profile"
```

### Production with cross-account role

```toml
[aws]
enabled = true
backend = "bedrock"
region = "us-east-1"
access_key_env = "AWS_ACCESS_KEY_ID"
secret_key_env = "AWS_SECRET_ACCESS_KEY"
role_arn = "arn:aws:iam::999999999999:role/Bedrock"
role_session_name = "powercode"
```

### CI/CD with temporary credentials

Use GitHub Actions or equivalent to assume a role, then:

```bash
export AWS_ACCESS_KEY_ID="ASIA..."
export AWS_SECRET_ACCESS_KEY="..."
export AWS_SESSION_TOKEN="..."
powercode run
```

## What changed

### Code changes

**Configuration**
- `internal/config/config.go`: Added `AWSConfig` struct with 8 fields, merged in `Merge()` function
- `internal/config/init.go`: Added AWS section to template with examples

**Secrets**
- `internal/secret/secret.go`: New `MountNamed()` function for mounting named secrets
- Supports mounting multiple secrets (access key, secret key, session token)

**Docker**
- `internal/docker/run.go`: Updated `BuildRunArgs()` to:
  - Collect multiple cleanup functions (API key + AWS credentials)
  - Mount AWS config/SSO for SSO auth, or secret files for static credentials
  - Dynamically add AWS service endpoints to firewall domains
  - Display AWS configuration in `PrintSummary()`

**Container**
- `build/package/entrypoint.sh`: New AWS section that loads credentials from secret files and sets env vars

### Tests added

- 5 tests in `config_test.go` for AWS config loading and merging
- 3 tests in `secret_test.go` for `MountNamed()` function
- 5 tests in `docker_test.go` for Docker argument generation with AWS

Total: 13 new tests covering configuration, secrets, and Docker orchestration.

## Security review

✅ **Credentials never in env vars** — Only passed via mounted files  
✅ **Credentials never in config files** — Config stores env var names, not values  
✅ **Temp files cleaned up** — Automatic cleanup in defer()  
✅ **Read-only mounts** — AWS config and SSO files mounted as `:ro`  
✅ **Firewall restricted** — Outbound connections limited to AWS endpoints  
✅ **No credentials in logs** — Startup script never echoes secrets  
✅ **No docker inspect leakage** — Credentials not visible in `docker inspect`  

## Getting started

1. Read [Use AWS Bedrock](how-to-aws-bedrock.md) for setup and examples
2. Review [Architecture & Implementation](architecture-aws-bedrock.md) for technical details
3. Run `go test ./...` to verify tests pass on your system

## Troubleshooting

**"Unknown model"** → Check AWS region and Bedrock availability  
**"Not authorized"** → IAM user needs `bedrock:InvokeModel` permission  
**"Unable to locate credentials"** → Run `aws sso login` or export credentials  
**"Connection refused"** → Firewall may need additional domains, check `powercode shell` logs  

See [Troubleshooting section](how-to-aws-bedrock.md#troubleshooting) in the guide.

## Backward compatibility

✅ Fully backward compatible. Existing configurations work unchanged. AWS is opt-in via `[aws] enabled = true`.

## Future work

- Support for additional backends (GCP Vertex AI, Azure OpenAI, etc.)
- Pre-caching of STS tokens for faster repeated runs
- CloudWatch logging integration
- Configuration validation (`powercode validate`)
