package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// GenerateConfigFile creates a powercode.toml in the current directory.
// It fails if the file already exists.
func GenerateConfigFile() error {
	if _, err := os.Stat(LocalConfigFile); err == nil {
		return fmt.Errorf("%s already exists", LocalConfigFile)
	}

	name := filepath.Base(mustGetwd())

	content := fmt.Sprintf(`# powercode project configuration
# https://github.com/jalet/powercode

name = %q
provider = "claude"
folders = ["."]
# api_key_env = "ANTHROPIC_API_KEY"
auto_update = false
# Extra arguments passed directly to the provider command.
# Examples:
#   Claude: ["--dangerously-skip-permissions", "--mcp-server", "github"]
#   Codex:  ["--model", "o3"]
#   Aider:  ["--model", "sonnet", "--auto-commits"]
# provider_args = []

[firewall]
enabled = true
# extra_domains = ["pypi.org"]

[rtk]
enabled = true

# [aws]
# enabled = true
# backend = "bedrock"
# region  = "eu-west-1"
#
# Static credentials (CI / service accounts):
#   access_key_env  = "AWS_ACCESS_KEY_ID"
#   secret_key_env  = "AWS_SECRET_ACCESS_KEY"
#   session_token_env = "AWS_SESSION_TOKEN"
#
# SSO via corporate IdP (employees):
#   sso_profile = "my-corp-profile"
#
# Assume role (chained from SSO or static):
#   role_arn          = "arn:aws:iam::123456789012:role/BedrockAccess"
#   role_session_name = "powercode"
`, name)

	return os.WriteFile(LocalConfigFile, []byte(content), 0644)
}

func mustGetwd() string {
	wd, err := os.Getwd()
	if err != nil {
		return "project"
	}
	return wd
}
