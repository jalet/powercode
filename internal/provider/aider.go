package provider

func init() {
	Register(Provider{
		Name:      "aider",
		Runtime:   "python",
		Package:   "aider-chat",
		Install:   "pip install --user aider-chat",
		Command:   "aider",
		ConfigDir: "/home/coder/.aider",
		APIKeyEnv: "OPENAI_API_KEY",
		Domains:   []string{"api.openai.com", "api.anthropic.com"},
		RTKAgent:  "none",
	})
}
