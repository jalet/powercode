package provider

func init() {
	Alias("openai", "codex")
	Register(Provider{
		Name:      "codex",
		Runtime:   "node",
		Package:   "@openai/codex",
		Install:   "npm install -g @openai/codex@latest",
		Command:   "codex",
		ConfigDir: "/home/node/.codex",
		HomeDir:   "/home/node",
		APIKeyEnv: "OPENAI_API_KEY",
		Domains:   []string{"api.openai.com"},
		RTKAgent:  "--codex",
	})
}
