# Use AWS Bedrock

Add the `[aws]` section to `powercode.toml`:

```toml
[aws]
enabled = true
backend = "bedrock"
region  = "eu-west-1"
```

Then run `powercode run`. The startup summary shows the active backend.

## Authentication

### SSO (recommended)

```toml
[aws]
enabled    = true
backend    = "bedrock"
region     = "eu-west-1"
sso_profile = "my-corp-profile"
```

Log in on the host before running:

```bash
aws sso login --profile my-corp-profile
```

powercode mounts your AWS config and SSO token cache read-only — no long-lived credentials are written to the container.

### Static credentials

```toml
[aws]
enabled         = true
backend         = "bedrock"
region          = "us-east-1"
access_key_env  = "AWS_ACCESS_KEY_ID"
secret_key_env  = "AWS_SECRET_ACCESS_KEY"
session_token_env = "AWS_SESSION_TOKEN"  # optional
```

Export the credentials on the host and run `powercode run`. Credentials are written as secret files (mode 0600) inside the container — they don't appear in `docker inspect` output.

### Cross-account role

Combine either auth method above with `role_arn` to assume a role before calling Bedrock:

```toml
[aws]
enabled           = true
backend           = "bedrock"
region            = "us-east-1"
sso_profile       = "my-corp-profile"
role_arn          = "arn:aws:iam::123456789012:role/BedrockAccess"
role_session_name = "powercode"
```

## IAM permissions

The identity calling Bedrock needs at minimum:

```json
{
  "Effect": "Allow",
  "Action": [
    "bedrock:InvokeModel",
    "bedrock:InvokeModelWithResponseStream"
  ],
  "Resource": "*"
}
```

## Troubleshooting

**"Not authorized to perform: bedrock:InvokeModel"** — Attach the policy above to your IAM user, role, or SSO permission set.

**"Unable to locate credentials"** — Re-run `aws sso login` (SSO) or verify `AWS_ACCESS_KEY_ID` is exported (static).

**"Model not available"** — Not all regions have Claude models. Check with:

```bash
aws bedrock list-foundation-models --region eu-west-1
```
