# Use AWS Bedrock as your AI backend

powercode can run Claude Code and other AI providers against [AWS Bedrock](https://aws.amazon.com/bedrock/) instead of calling the Anthropic API directly. This guide covers setup, authentication methods, and common configurations.

## When to use AWS Bedrock

- **Corporate compliance**: Your organization requires all AI workloads to run within AWS infrastructure
- **VPC isolation**: Your projects must stay within a private AWS network
- **Cost optimization**: You have existing AWS credits or committed spend
- **Model variety**: You want to run Claude, Llama, Mistral, or other models via the same Bedrock interface
- **Data residency**: Your data must stay in a specific AWS region

## Prerequisites

- An AWS account with Bedrock access enabled in your target region
- AWS credentials configured on your host (see authentication methods below)
- Claude Code installed in your Docker image (via `make build`)

## Enable AWS Bedrock

Add the `[aws]` section to your `powercode.toml`:

```toml
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"
```

Replace `eu-west-1` with your target region. Bedrock is available in:
- `us-east-1` (N. Virginia)
- `us-west-2` (Oregon)
- `eu-west-1` (Ireland)
- `ap-south-1` (Mumbai)
- and others — check [AWS docs](https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html)

Then run:

```bash
export ANTHROPIC_API_KEY=""  # Clear this if set; Claude will use Bedrock instead
powercode run
```

The startup summary shows your AWS backend:

```
  powercode — launching container
  ─────────────────────────────────
  project    myapp
  provider   claude
  aws        bedrock (eu-west-1)
  aws auth   SSO profile "my-profile"
```

## Authentication methods

powercode supports three AWS authentication patterns. Choose one based on your setup.

### 1. AWS SSO (recommended for employees)

If your organization uses AWS Identity Center (formerly AWS SSO) via a corporate IdP:

```toml
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"
sso_profile = "my-corp-profile"
```

**Setup:**

```bash
# Configure your SSO profile once (interactive, ~1 min)
aws configure sso --profile my-corp-profile
# Prompts for: SSO start URL, region, account ID, role, profile name

# Log in (required before first use, then valid for ~12 hours)
aws sso login --profile my-corp-profile

# Verify
aws sts get-caller-identity --profile my-corp-profile
```

When you run `powercode run`, the container mounts your AWS config and SSO token cache (read-only) and authenticates via `AWS_PROFILE`. No long-lived credentials are exposed.

**Advantages:**
- No long-lived API keys on your machine
- Automatic re-authentication via corporate IdP
- Works across multiple AWS accounts
- Browser-based login (familiar to corporate users)

### 2. Static credentials (for CI/automation)

For service accounts or CI/CD environments with permanent credentials:

```toml
[aws]
enabled = true
backend = "bedrock"
region = "us-east-1"
access_key_env = "AWS_ACCESS_KEY_ID"
secret_key_env = "AWS_SECRET_ACCESS_KEY"
session_token_env = "AWS_SESSION_TOKEN"  # optional, for temporary credentials
```

**Setup:**

```bash
# Export credentials on your host
export AWS_ACCESS_KEY_ID="AKIA..."
export AWS_SECRET_ACCESS_KEY="wJal..."
# session token only needed if using temporary credentials (STS AssumeRole output)

# Run powercode
powercode run
```

The credentials are never stored in the container's environment — instead, powercode writes them to temporary files (mode 0600) inside the container at startup, then reads them into the AWS SDK.

**For temporary credentials** (from `aws sts assume-role`):

```bash
ROLE_OUTPUT=$(aws sts assume-role --role-arn arn:aws:iam::123456789012:role/Bedrock --role-session-name powercode)
export AWS_ACCESS_KEY_ID=$(echo $ROLE_OUTPUT | jq -r '.Credentials.AccessKeyId')
export AWS_SECRET_ACCESS_KEY=$(echo $ROLE_OUTPUT | jq -r '.Credentials.SecretAccessKey')
export AWS_SESSION_TOKEN=$(echo $ROLE_OUTPUT | jq -r '.Credentials.SessionToken')
powercode run
```

**In CI/CD** (GitHub Actions example):

```yaml
- name: Configure AWS credentials
  uses: aws-actions/configure-aws-credentials@v2
  with:
    role-to-assume: arn:aws:iam::${{ secrets.AWS_ACCOUNT }}:role/Bedrock
    aws-region: eu-west-1

- name: Run powercode
  run: powercode run
```

The `configure-aws-credentials` action exports the credentials, and powercode picks them up automatically.

### 3. Chained assume-role (cross-account access)

For more complex setups where SSO or static credentials need to assume a role:

```toml
[aws]
enabled = true
backend = "bedrock"
region = "us-east-1"
sso_profile = "my-corp-profile"  # or static credentials above
role_arn = "arn:aws:iam::123456789012:role/Bedrock"
role_session_name = "powercode"
```

This tells the AWS SDK: "First authenticate via the given profile/credentials, then assume this role."

The role must trust the base identity (the SSO profile or the AWS account of your static credentials).

**Trust policy example** (in the Bedrock role):

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": "arn:aws:iam::123456789012:role/CorpSSO"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

The AWS SDK handles the assume-role call automatically when you provide both `sso_profile` (or static credentials) and `role_arn`.

## Grant Bedrock permissions

Your IAM user, role, or SSO permission set needs `bedrock:InvokeModel`. Create a policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "*"
    }
  ]
}
```

Or restrict to specific model IDs:

```json
{
  "Effect": "Allow",
  "Action": [
    "bedrock:InvokeModel",
    "bedrock:InvokeModelWithResponseStream"
  ],
  "Resource": [
    "arn:aws:bedrock:*::foundation-model/anthropic.claude-*"
  ]
}
```

Attach this to your SSO permission set or IAM user/role.

## Firewall whitelisting

When AWS Bedrock is enabled, powercode automatically whitelists the required AWS endpoints:

- `bedrock-runtime.<region>.amazonaws.com` — model invocation
- `bedrock.<region>.amazonaws.com` — service API
- `sts.<region>.amazonaws.com` — STS (for role assumption)
- `sts.amazonaws.com` — global STS endpoint

For SSO, additional domains are whitelisted:

- `portal.sso.<region>.amazonaws.com` — SSO portal
- `oidc.<region>.amazonaws.com` — OpenID Connect provider
- `signin.aws.amazon.com` — AWS sign-in

These are added to `POWERCODE_EXTRA_DOMAINS` automatically — no manual configuration needed.

## Verify your setup

1. **Test AWS CLI directly** (from your host):

   ```bash
   aws sts get-caller-identity --region eu-west-1
   ```

   This should return your account ID, user ARN, and assumed role (if any).

2. **Run a container and check env vars** (inside the container):

   ```bash
   powercode run --firewall=false
   # Inside the container, in Claude Code or bash:
   env | grep AWS
   echo $AWS_REGION
   ```

3. **Verify credentials are not in the Docker environment**:

   ```bash
   docker inspect powercode-myapp | grep AWS_ACCESS_KEY
   ```

   Should return nothing — credentials are only in `/run/secrets/`.

4. **Test a Claude Code session**:

   ```bash
   powercode run
   # Inside Claude, type:
   # "What AWS region am I running in? Print your system info."
   ```

   Claude should report your region and confirm it's using Bedrock.

## Troubleshooting

### "Unknown model" or "Model not available"

Bedrock doesn't support all Claude models, and availability depends on your region. Verify:

```bash
aws bedrock list-foundation-models --region eu-west-1
```

Look for `anthropic.claude-*` models. Claude Code defaults to the latest available model. If your region doesn't have Claude, try another region or contact AWS support to enable Bedrock in your account.

### "Not authorized to perform: bedrock:InvokeModel"

Your IAM user/role/SSO permission set lacks `bedrock:InvokeModel` permission. Attach the policy above and retry.

### "Unable to locate credentials"

powercode tried to authenticate but couldn't find credentials. Check:

```bash
# If using SSO:
aws sso login --profile my-corp-profile

# If using static credentials:
echo $AWS_ACCESS_KEY_ID
echo $AWS_SECRET_ACCESS_KEY

# Verify region is correct:
echo $AWS_REGION  # or check powercode.toml
```

### "No route to host" or connection timeout

The container can't reach AWS. Likely causes:

1. **Firewall blocked** — Check if your host firewall or VPN is blocking AWS endpoints
2. **No internet** — The container network is isolated; check your Docker and host network
3. **VPC restrictions** — If inside a VPC, ensure your subnet has an internet gateway or NAT gateway for AWS service endpoints

Test from the host:

```bash
curl -I https://bedrock-runtime.eu-west-1.amazonaws.com
```

### Credentials leak in logs

powercode never logs credential values — they're read from encrypted temp files. If you see credentials in logs, they likely came from:

1. Your shell history (if you exported them as `export AWS_...=value` on the command line)
2. Your `.aws/credentials` file (which powercode never mounts)
3. Debug output from the AWS CLI (disable via `AWS_DEBUG=0` or similar)

To be safe, rotate any credentials you suspect were exposed.

## Configuration reference

```toml
[aws]
# Enable AWS Bedrock backend
enabled = true

# Backend name (currently only "bedrock" is supported)
backend = "bedrock"

# AWS region where Bedrock is available (required)
region = "eu-west-1"

# --- Choose ONE of the following authentication methods ---

# SSO via corporate IdP
sso_profile = "my-corp-profile"

# OR static credentials (environment variable names, not values)
access_key_env = "AWS_ACCESS_KEY_ID"
secret_key_env = "AWS_SECRET_ACCESS_KEY"
session_token_env = "AWS_SESSION_TOKEN"  # optional

# --- Optional: cross-account role assumption ---

# Role ARN to assume (used with either SSO or static credentials above)
role_arn = "arn:aws:iam::123456789012:role/BedrockAccess"

# Session name for assumed role (cosmetic, appears in CloudTrail logs)
role_session_name = "powercode"
```

## Examples

### Development with corporate SSO

```toml
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"
sso_profile = "my-profile"
```

Run once:

```bash
aws sso login --profile my-profile
```

Then:

```bash
powercode run
```

The container automatically uses your SSO credentials.

### CI/CD with GitHub Actions

```yaml
jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      id-token: write
      contents: read
    steps:
      - uses: actions/checkout@v3
      - uses: aws-actions/configure-aws-credentials@v2
        with:
          role-to-assume: arn:aws:iam::${{ secrets.AWS_ACCOUNT }}:role/GitHub
          aws-region: us-east-1
      - run: docker build -t powercode:latest .
      - run: powercode run
```

### Multiple environments

**~/.config/powercode/config.toml** (global defaults):

```toml
provider = "claude"

[aws]
enabled = true
backend = "bedrock"
sso_profile = "my-profile"
```

**project-a/powercode.toml** (dev, uses default SSO):

```toml
name = "project-a"
region = "eu-west-1"
folders = ["."]
```

**project-b/powercode.toml** (prod, assumes a role):

```toml
name = "project-b"
region = "us-east-1"
folders = ["."]

[aws]
role_arn = "arn:aws:iam::999999999999:role/ProdBedrock"
role_session_name = "powercode"
```

### Temporary credentials from assume-role

```bash
# Assume a role and export the credentials
CREDS=$(aws sts assume-role \
  --role-arn arn:aws:iam::123456789012:role/Bedrock \
  --role-session-name powercode-session)

export AWS_ACCESS_KEY_ID=$(echo $CREDS | jq -r '.Credentials.AccessKeyId')
export AWS_SECRET_ACCESS_KEY=$(echo $CREDS | jq -r '.Credentials.SecretAccessKey')
export AWS_SESSION_TOKEN=$(echo $CREDS | jq -r '.Credentials.SessionToken')

# Run powercode (credentials are temporary, valid for 1 hour)
powercode run

# Cleanup (optional)
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN
```

## Security considerations

- **No long-lived credentials in plaintext**: Static credentials are written to temp files (mode 0600) and removed when the container stops. They never appear in `docker inspect` output.
- **No credentials files mounted**: When using SSO, only `~/.aws/config` and `~/.aws/sso/` are mounted (read-only), never `~/.aws/credentials`.
- **Environment isolation**: Each container has its own secret files, isolated from the host and other containers.
- **CloudTrail logging**: All Bedrock API calls are logged in CloudTrail, attributable to your IAM identity.
- **Firewall-protected**: Outbound connections are restricted to AWS service endpoints via the firewall.

## See also

- **[Manage the firewall](how-to-firewall.md)** — whitelist additional domains if needed
- **[AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/)** — official AWS documentation
- **[AWS IAM best practices](https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html)** — secure credential handling
