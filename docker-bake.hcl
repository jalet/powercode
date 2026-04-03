variable "REGISTRY" {
  default = "ghcr.io/jalet/powercode"
}

variable "TAG" {
  default = "latest"
}

variable "NODE_VERSION" {
  default = "20"
}

variable "PYTHON_VERSION" {
  default = "3.12"
}

variable "RTK_REPO" {
  default = "https://github.com/coder/rtk"
}

variable "CLAUDE_VERSION" {
  default = "latest"
}

variable "CODEX_VERSION" {
  default = "latest"
}

variable "GEMINI_VERSION" {
  default = "latest"
}

variable "AIDER_VERSION" {
  default = "latest"
}

# Compute tags for a provider
function "provider_tags" {
  params = [provider_name, tag]
  result = flatten([
    ["${REGISTRY}:${provider_name}-${tag}"],
    tag == "latest" ? ["${REGISTRY}:${provider_name}"] : [],
    provider_name == "claude" && tag == "latest" ? ["${REGISTRY}:latest"] : [],
  ])
}

# ─── Base targets ─────────────────────────────────────────────────────────────

target "_base" {
  labels = {
    "org.opencontainers.image.source" = "https://github.com/jalet/powercode"
    "org.opencontainers.image.licenses" = "MIT"
  }
  cache-from = ["type=gha"]
  cache-to   = ["type=gha,mode=max"]
}

target "_node" {
  inherits   = ["_base"]
  dockerfile = "Dockerfile.node"
  args = {
    NODE_VERSION = NODE_VERSION
    RTK_REPO     = RTK_REPO
  }
}

target "_python" {
  inherits   = ["_base"]
  dockerfile = "Dockerfile.python"
  args = {
    PYTHON_VERSION = PYTHON_VERSION
    RTK_REPO       = RTK_REPO
  }
}

# ─── Provider targets ─────────────────────────────────────────────────────────

target "claude" {
  inherits = ["_node"]
  context  = "build/package"
  args = {
    PROVIDER_NAME    = "claude"
    PROVIDER_PACKAGE = "@anthropic-ai/claude-code"
    PROVIDER_VERSION = CLAUDE_VERSION
    PROVIDER_COMMAND = "claude"
    RTK_AGENT        = ""
  }
  tags = provider_tags("claude", TAG)
}

target "codex" {
  inherits = ["_node"]
  context  = "build/package"
  args = {
    PROVIDER_NAME    = "codex"
    PROVIDER_PACKAGE = "@openai/codex"
    PROVIDER_VERSION = CODEX_VERSION
    PROVIDER_COMMAND = "codex"
    RTK_AGENT        = "--codex"
  }
  tags = provider_tags("codex", TAG)
}

target "gemini" {
  inherits = ["_node"]
  context  = "build/package"
  args = {
    PROVIDER_NAME    = "gemini"
    PROVIDER_PACKAGE = "@google/gemini-cli"
    PROVIDER_VERSION = GEMINI_VERSION
    PROVIDER_COMMAND = "gemini"
    RTK_AGENT        = "--gemini"
  }
  tags = provider_tags("gemini", TAG)
}

target "aider" {
  inherits = ["_python"]
  context  = "build/package"
  args = {
    PROVIDER_NAME    = "aider"
    PROVIDER_PACKAGE = "aider-chat"
    PROVIDER_VERSION = AIDER_VERSION
    PROVIDER_COMMAND = "aider"
    RTK_AGENT        = "none"
  }
  tags = provider_tags("aider", TAG)
}

# ─── Groups ──────────────────────────────────────────────────────────────────

group "node-providers" {
  targets = ["claude", "codex", "gemini"]
}

group "default" {
  targets = ["claude", "codex", "gemini", "aider"]
}
