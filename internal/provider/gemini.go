package provider

func init() {
	Register(Provider{
		Name:      "gemini",
		Runtime:   "node",
		Package:   "@google/gemini-cli",
		Install:   "npm install -g @google/gemini-cli@latest",
		Command:   "gemini",
		ConfigDir: "/home/node/.gemini",
		HomeDir:   "/home/node",
		APIKeyEnv: "GEMINI_API_KEY",
		Domains:   []string{"generativelanguage.googleapis.com"},
		RTKAgent:  "--gemini",
	})
}
