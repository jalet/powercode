package provider

func init() {
	Register(Provider{
		Name:      "claude",
		Runtime:   "claude",
		Package:   "",
		Install:   "curl -fsSL https://claude.ai/install.sh | bash",
		Command:   "claude",
		ConfigDir: "/home/node/.claude",
		HomeDir:   "/home/node",
		APIKeyEnv: "ANTHROPIC_API_KEY",
		Domains: []string{
			"api.anthropic.com",
			"claude.ai",
			"console.anthropic.com",
			"auth.anthropic.com",
			"statsig.anthropic.com",
			"sentry.io",
		},
		RTKAgent: "",
	})
}
