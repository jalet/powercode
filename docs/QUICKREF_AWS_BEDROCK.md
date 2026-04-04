# AWS Bedrock Quick Reference

## Enable Bedrock in 2 steps

### Step 1: Configure

Add to `powercode.toml`:

```toml
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"          # Choose your region
sso_profile = "my-profile"    # For SSO, OR use static credentials below
# access_key_env = "AWS_ACCESS_KEY_ID"     # For CI/CD
# secret_key_env = "AWS_SECRET_ACCESS_KEY"
```

### Step 2: Authenticate

```bash
# For SSO (one-time):
aws sso login --profile my-profile

# For static credentials:
export AWS_ACCESS_KEY_ID="AKIA..."
export AWS_SECRET_ACCESS_KEY="..."

# Run powercode
powercode run
```

## Configuration options

| Option | Required? | Example | Purpose |
|--------|-----------|---------|---------|
| `enabled` | ✅ Yes | `true` | Enable Bedrock |
| `backend` | ✅ Yes | `"bedrock"` | Backend (only option for now) |
| `region` | ✅ Yes | `"eu-west-1"` | AWS region |
| `sso_profile` | ❌ No* | `"my-profile"` | SSO profile name |
| `access_key_env` | ❌ No* | `"AWS_ACCESS_KEY_ID"` | Env var with access key |
| `secret_key_env` | ❌ No* | `"AWS_SECRET_ACCESS_KEY"` | Env var with secret key |
| `session_token_env` | ❌ No | `"AWS_SESSION_TOKEN"` | Temp credentials only |
| `role_arn` | ❌ No | `"arn:aws:iam::123:role/..."` | Role to assume |
| `role_session_name` | ❌ No | `"powercode"` | Name in CloudTrail logs |

*Choose one: either `sso_profile` OR `access_key_env`/`secret_key_env`

## Common patterns

### Development with SSO

```toml
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"
sso_profile = "my-profile"
```

Run:
```bash
aws sso login --profile my-profile
powercode run
```

### CI/CD with GitHub Actions

```yaml
- uses: aws-actions/configure-aws-credentials@v2
  with:
    role-to-assume: arn:aws:iam::${{ secrets.AWS_ACCOUNT }}:role/Bedrock
    aws-region: us-east-1
- run: powercode run
```

Config:
```toml
[aws]
enabled = true
backend = "bedrock"
region = "us-east-1"
```

### Cross-account with SSO

```toml
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"
sso_profile = "my-profile"
role_arn = "arn:aws:iam::999999999999:role/Bedrock"
role_session_name = "powercode"
```

### Temporary credentials (from assume-role)

```bash
CREDS=$(aws sts assume-role --role-arn arn:aws:iam::123:role/Bedrock ...)
export AWS_ACCESS_KEY_ID=$(echo $CREDS | jq -r '.Credentials.AccessKeyId')
export AWS_SECRET_ACCESS_KEY=$(echo $CREDS | jq -r '.Credentials.SecretAccessKey')
export AWS_SESSION_TOKEN=$(echo $CREDS | jq -r '.Credentials.SessionToken')
powercode run
```

Config:
```toml
[aws]
enabled = true
backend = "bedrock"
region = "eu-west-1"
access_key_env = "AWS_ACCESS_KEY_ID"
secret_key_env = "AWS_SECRET_ACCESS_KEY"
session_token_env = "AWS_SESSION_TOKEN"
```

## Verify setup

### Check AWS identity

```bash
aws sts get-caller-identity --region eu-west-1
```

Should show: Account ID, User ARN, Assumed Role

### Test Bedrock access

```bash
aws bedrock list-foundation-models --region eu-west-1 | grep claude
```

Should list available Claude models

### Check firewall domains

```bash
docker inspect powercode-myapp | grep AWS
curl https://bedrock-runtime.eu-west-1.amazonaws.com
```

Should reach AWS endpoints

## Required IAM permissions

```json
{
  "Effect": "Allow",
  "Action": [
    "bedrock:InvokeModel",
    "bedrock:InvokeModelWithResponseStream"
  ],
  "Resource": "arn:aws:bedrock:*::foundation-model/anthropic.claude-*"
}
```

## Troubleshooting

| Error | Fix |
|-------|-----|
| `Unknown model` | Check region availability: `aws bedrock list-foundation-models --region $REGION` |
| `Not authorized` | Add IAM permission: `bedrock:InvokeModel` |
| `Unable to locate credentials` | Run `aws sso login --profile X` or export `AWS_*` vars |
| `Connection refused` | Check internet; firewall may need domains |
| `Credentials leak in logs` | Never export credentials; use `aws sso login` instead |

## Supported regions

Check AWS docs for current list, but typically:

- `us-east-1` (N. Virginia)
- `us-west-2` (Oregon)
- `eu-west-1` (Ireland)
- `ap-south-1` (Mumbai)

## More info

- Full guide: [Use AWS Bedrock](how-to-aws-bedrock.md)
- Architecture: [AWS Bedrock Integration](architecture-aws-bedrock.md)
- Configuration: [Configure a project](how-to-configure.md)
