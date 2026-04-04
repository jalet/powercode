# AWS Bedrock Integration — Documentation Index

Complete documentation for the AWS Bedrock feature. Start with the guide that matches your role.

## For Users

### 🚀 Just getting started?
→ **[AWS Bedrock Quick Reference](QUICKREF_AWS_BEDROCK.md)** (4 min read)
- 2-step setup
- Common patterns
- Configuration table
- Troubleshooting checklist

### 📖 Want the full story?
→ **[Use AWS Bedrock as Your AI Backend](how-to-aws-bedrock.md)** (15 min read)
- Complete setup guide
- Three authentication methods with examples
- Granting IAM permissions
- 6+ real-world configurations
- Detailed troubleshooting with solutions
- Security considerations

### 🔍 Just want the highlights?
→ **[Feature Summary](FEATURE_AWS_BEDROCK.md)** (5 min read)
- What's new
- Feature checklist
- Code changes overview
- Security review

## For Contributors & Maintainers

### 🏗️ How does it work?
→ **[Architecture & Implementation](architecture-aws-bedrock.md)** (20 min read)
- Three-layer architecture
- Configuration layer design
- Secrets management (`MountNamed()`)
- Docker orchestration
- Container startup flow
- Testing strategy
- Security model
- Future enhancements

## Quick Navigation

| Question | Document |
|----------|----------|
| How do I set up Bedrock? | [Quick Ref](QUICKREF_AWS_BEDROCK.md) or [Full Guide](how-to-aws-bedrock.md) |
| What authentication methods are supported? | [Full Guide — Authentication methods](how-to-aws-bedrock.md#authentication-methods) |
| How do I use SSO? | [Full Guide — AWS SSO](how-to-aws-bedrock.md#1-aws-sso-recommended-for-employees) |
| How do I use static credentials? | [Full Guide — Static credentials](how-to-aws-bedrock.md#2-static-credentials-for-ciautomation) |
| What IAM permissions do I need? | [Full Guide — Grant Bedrock permissions](how-to-aws-bedrock.md#grant-bedrock-permissions) or [Quick Ref](QUICKREF_AWS_BEDROCK.md#required-iam-permissions) |
| How do I verify my setup? | [Full Guide — Verify setup](how-to-aws-bedrock.md#verify-your-setup) or [Quick Ref](QUICKREF_AWS_BEDROCK.md#verify-setup) |
| I'm getting an error. What do I do? | [Full Guide — Troubleshooting](how-to-aws-bedrock.md#troubleshooting) or [Quick Ref — Troubleshooting table](QUICKREF_AWS_BEDROCK.md#troubleshooting) |
| How does the feature work internally? | [Architecture](architecture-aws-bedrock.md) |
| What security measures are in place? | [Architecture — Security model](architecture-aws-bedrock.md#security-model) |
| How do I add tests? | [Architecture — Testing strategy](architecture-aws-bedrock.md#testing-strategy) |
| What's planned next? | [Architecture — Future enhancements](architecture-aws-bedrock.md#future-enhancements) |

## Feature Highlights

✅ **Three authentication methods**: SSO, static credentials, cross-account roles  
✅ **Secure credential handling**: Never in env vars, always mounted as read-only files  
✅ **Automatic firewall setup**: AWS endpoints whitelisted automatically  
✅ **Regional endpoint support**: Domains correctly interpolated by region  
✅ **Zero-change provider API**: Transparent to users; works with existing Claude Code configs  
✅ **Backward compatible**: Opt-in via config; doesn't affect existing projects  

## Related Documentation

- **[Configure a project](how-to-configure.md)** — `powercode.toml` reference (includes AWS section)
- **[Manage the firewall](how-to-firewall.md)** — how firewall works (AWS domains are auto-whitelisted)
- **[Main README](../README.md)** — project overview

## Getting Started in 5 Minutes

1. Check prerequisites:
   ```bash
   aws sts get-caller-identity  # Verify AWS CLI is configured
   ```

2. Create/update `powercode.toml`:
   ```toml
   [aws]
   enabled = true
   backend = "bedrock"
   region = "eu-west-1"
   sso_profile = "my-profile"
   ```

3. Authenticate:
   ```bash
   aws sso login --profile my-profile
   ```

4. Run:
   ```bash
   powercode run
   ```

5. Verify:
   ```bash
   # Inside Claude Code:
   # "What AWS region am I in?"
   ```

## Documentation Statistics

| Document | Length | Audience |
|----------|--------|----------|
| how-to-aws-bedrock.md | 471 lines (13 KB) | Users (all levels) |
| QUICKREF_AWS_BEDROCK.md | 181 lines (4.2 KB) | Users (quick lookup) |
| FEATURE_AWS_BEDROCK.md | 162 lines (5.3 KB) | Product/stakeholders |
| architecture-aws-bedrock.md | 318 lines (13 KB) | Contributors/maintainers |
| **Total** | **1,132 lines (35.5 KB)** | **Comprehensive coverage** |

## Implementation Details

See [FEATURE_AWS_BEDROCK.md — Code changes](FEATURE_AWS_BEDROCK.md#code-changes) for:
- Files modified
- New functions added
- Tests written
- Configuration options

## Feedback & Questions

For questions about this feature:
1. Check the **[Troubleshooting section](how-to-aws-bedrock.md#troubleshooting)** (answers 80% of issues)
2. Review the **[Full Guide](how-to-aws-bedrock.md)** for detailed explanations
3. See **[Architecture](architecture-aws-bedrock.md)** for technical details
4. Check **[Contributing](contributing.md)** for development guidelines

---

**Last updated:** 2026-04-04  
**Feature status:** ✅ Complete and tested  
**Documentation status:** ✅ Comprehensive (4 guides + 2 updates)
