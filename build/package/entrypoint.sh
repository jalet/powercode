#!/usr/bin/env bash
set -e

# ─── 1. API key from secret file ─────────────────────────────────────────────
if [ -n "${POWERCODE_SECRET_FILE:-}" ] && [ -f "${POWERCODE_SECRET_FILE}" ]; then
    ANTHROPIC_API_KEY=$(cat "${POWERCODE_SECRET_FILE}")
    export ANTHROPIC_API_KEY
    unset POWERCODE_SECRET_FILE
fi

# ─── 2. AWS Bedrock ──────────────────────────────────────────────────────────
if [ -n "${POWERCODE_AWS_BACKEND:-}" ]; then
    export CLAUDE_CODE_USE_BEDROCK=1
    [ -n "${POWERCODE_AWS_REGION:-}" ] && export AWS_REGION="$POWERCODE_AWS_REGION"

    # Static credentials from secret files
    if [ -f /run/secrets/aws_access_key_id ]; then
        AWS_ACCESS_KEY_ID=$(cat /run/secrets/aws_access_key_id)
        export AWS_ACCESS_KEY_ID
    fi
    if [ -f /run/secrets/aws_secret_key ]; then
        AWS_SECRET_ACCESS_KEY=$(cat /run/secrets/aws_secret_key)
        export AWS_SECRET_ACCESS_KEY
    fi
    if [ -f /run/secrets/aws_session_token ]; then
        AWS_SESSION_TOKEN=$(cat /run/secrets/aws_session_token)
        export AWS_SESSION_TOKEN
    fi

    # SSO: no action needed — AWS SDK reads from mounted
    # ~/.aws/config and ~/.aws/sso/ via AWS_PROFILE env var

    echo "☁  AWS Bedrock enabled (${AWS_REGION:-not set})"
fi

# ─── 3. Seed persistent volume ───────────────────────────────────────────────
# Claude native: seed ~/.local if binary missing or broken.
# /opt/local-seed is outside $HOME so the homeDir volume mount cannot shadow it.
if [ -d "/opt/local-seed" ]; then
    if ! command -v "${POWERCODE_COMMAND:-claude}" >/dev/null 2>&1; then
        echo "[powercode] seeding ~/.local from image..."
        cp -a --no-preserve=timestamps /opt/local-seed/. "${HOME}/.local/"
    fi
fi

# Node providers: seed npm-global if binary missing or broken
if [ -d "/usr/local/share/npm-global-seed" ]; then
    if ! command -v "${POWERCODE_COMMAND:-claude}" >/dev/null 2>&1; then
        echo "[powercode] seeding npm-global from image..."
        cp -a --no-preserve=timestamps /usr/local/share/npm-global-seed/. /usr/local/share/npm-global/
    fi
fi

# Python providers: seed .local if binary missing or broken
if [ -d "/home/coder/.local-seed" ]; then
    if ! command -v "${POWERCODE_COMMAND:-aider}" >/dev/null 2>&1; then
        echo "[powercode] seeding .local from image..."
        cp -a --no-preserve=timestamps /home/coder/.local-seed/. /home/coder/.local/
    fi
fi

# ─── 4. Restore Claude config if missing ─────────────────────────────────────
# .claude.json lives in $HOME (homeDir volume), but .claude/ backups live on
# the separate dataDir volume. Restore the latest backup if config is gone.
if [ ! -f "${HOME}/.claude.json" ]; then
    LATEST_BACKUP=$(find "${HOME}/.claude/backups" -maxdepth 1 -name '.claude.json.backup.*' -printf '%T@ %p\n' 2>/dev/null | sort -rn | head -1 | cut -d' ' -f2-)
    if [ -n "${LATEST_BACKUP}" ]; then
        echo "[powercode] restoring Claude config from backup..."
        cp "${LATEST_BACKUP}" "${HOME}/.claude.json"
    fi
fi

# ─── 5. Auto-update ──────────────────────────────────────────────────────────
if [ "${POWERCODE_AUTO_UPDATE:-0}" = "1" ]; then
    echo "[powercode] auto-updating provider..."
    if [ -d "/opt/local-seed" ] && command -v "${POWERCODE_COMMAND:-claude}" >/dev/null 2>&1; then
        "${POWERCODE_COMMAND:-claude}" update 2>&1 || true
    elif [ -d "/usr/local/share/npm-global-seed" ]; then
        npm update -g "${POWERCODE_COMMAND:-claude}" 2>&1 || true
    elif [ -d "/home/coder/.local-seed" ]; then
        pip install --upgrade --user "${POWERCODE_COMMAND:-aider}" 2>&1 || true
    fi
fi

# ─── 6. Firewall ─────────────────────────────────────────────────────────────
if [ "${POWERCODE_FIREWALL_DISABLED:-0}" = "1" ]; then
    echo "[powercode] firewall disabled"
else
    echo "[powercode] initializing firewall..."
    sudo /usr/local/bin/init-firewall.sh || echo "[powercode] warning: firewall init failed"
fi

# ─── 7. RTK ──────────────────────────────────────────────────────────────────
# Re-run rtk init if hooks are missing (e.g. homeDir volume pre-dates RTK setup).
if [ "${POWERCODE_RTK_DISABLED:-0}" != "1" ] && command -v rtk >/dev/null 2>&1; then
    if [ ! -f "${HOME}/.claude/hooks/rtk-rewrite.sh" ]; then
        echo "[powercode] RTK hooks missing — running rtk init..."
        rtk init -g --auto-patch 2>&1 || echo "[powercode] warning: rtk init failed"
    fi
fi

if [ "${POWERCODE_RTK_DISABLED:-0}" = "1" ]; then
    echo "[powercode] RTK disabled — removing hooks"
    find /home -name ".claude" -type d 2>/dev/null | while read -r dir; do
        rm -f "${dir}/hooks/"*.sh 2>/dev/null || true
    done
    if [ -f "/home/node/.claude/settings.json" ]; then
        if jq 'del(.hooks)' /home/node/.claude/settings.json > /tmp/settings.json; then
            mv /tmp/settings.json /home/node/.claude/settings.json
        fi
    fi
fi

# ─── 8. Custom MCP servers ───────────────────────────────────────────────────
if [ -n "${POWERCODE_MCP_SERVERS:-}" ]; then
    settings="${HOME}/.claude/settings.json"
    [ -f "$settings" ] || echo '{}' > "$settings"
    if jq --argjson s "$POWERCODE_MCP_SERVERS" '.mcpServers = (.mcpServers // {}) * $s' \
            "$settings" > /tmp/settings.json; then
        mv /tmp/settings.json "$settings"
    else
        echo "[powercode] warning: failed to merge MCP servers into settings.json"
    fi
fi

# ─── 9. Plugin registries and enabled plugins ────────────────────────────────
if [ -n "${POWERCODE_PLUGIN_SETTINGS:-}" ]; then
    settings="${HOME}/.claude/settings.json"
    [ -f "$settings" ] || echo '{}' > "$settings"
    if jq --argjson s "$POWERCODE_PLUGIN_SETTINGS" '
            .extraKnownMarketplaces = (.extraKnownMarketplaces // {}) * ($s.extraKnownMarketplaces // {}) |
            .enabledPlugins = (.enabledPlugins // {}) * ($s.enabledPlugins // {})
        ' "$settings" > /tmp/settings.json; then
        mv /tmp/settings.json "$settings"
    else
        echo "[powercode] warning: failed to merge plugin settings into settings.json"
    fi
fi

# ─── 10. GPG agent forwarding ────────────────────────────────────────────────
# When a GPG socket is forwarded from the host, suppress any locally-started
# gpg-agent so it cannot shadow the forwarded socket, then fix permissions.
if [ "${POWERCODE_GPG_AGENT:-0}" = "1" ]; then
    gpgconf --kill gpg-agent 2>/dev/null || true
    if [ -d "${HOME}/.gnupg" ]; then
        chmod 700 "${HOME}/.gnupg"
        [ -S "${HOME}/.gnupg/S.gpg-agent" ] && chmod 600 "${HOME}/.gnupg/S.gpg-agent"
    fi
    echo "[powercode] GPG agent forwarded from host"
fi

# ─── 11. GitHub token — rewrite URLs to authenticated HTTPS ──────────────────
# When GITHUB_TOKEN is set, rewrite plain HTTPS GitHub URLs to token-auth.
# Also rewrite SSH URLs, but only when SSH_AUTH_SOCK is absent — if an SSH
# agent is forwarded we want git to use SSH for workspace remotes.
if [ -n "${GITHUB_TOKEN:-}" ]; then
    if [ -z "${SSH_AUTH_SOCK:-}" ]; then
        git config --global url."https://x-access-token:${GITHUB_TOKEN}@github.com/".insteadOf "git@github.com:"
    fi
    git config --global url."https://x-access-token:${GITHUB_TOKEN}@github.com/".insteadOf "https://github.com/"
fi

# ─── 12. Execute ─────────────────────────────────────────────────────────────
exec "$@"
