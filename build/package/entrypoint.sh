#!/usr/bin/env bash
set -e

# ─── 1. API key from secret file ─────────────────────────────────────────────
if [ -n "${POWERCODE_SECRET_FILE:-}" ] && [ -f "${POWERCODE_SECRET_FILE}" ]; then
    ANTHROPIC_API_KEY=$(cat "${POWERCODE_SECRET_FILE}")
    export ANTHROPIC_API_KEY
    unset POWERCODE_SECRET_FILE
fi

# ─── 2. Seed persistent volume ───────────────────────────────────────────────
# Claude native: seed ~/.local if binary missing
if [ -d "${HOME}/.local-seed" ]; then
    PROVIDER_BIN="${HOME}/.local/bin/${POWERCODE_COMMAND:-claude}"
    if [ ! -f "${PROVIDER_BIN}" ]; then
        echo "[powercode] seeding ~/.local from image..."
        cp -a --no-preserve=timestamps "${HOME}/.local-seed/." "${HOME}/.local/"
    fi
fi

# Node providers: seed npm-global if empty
if [ -d "/usr/local/share/npm-global-seed" ]; then
    PROVIDER_BIN="/usr/local/share/npm-global/bin/${POWERCODE_COMMAND:-claude}"
    if [ ! -f "${PROVIDER_BIN}" ]; then
        echo "[powercode] seeding npm-global from image..."
        cp -a --no-preserve=timestamps /usr/local/share/npm-global-seed/. /usr/local/share/npm-global/
    fi
fi

# Python providers: seed .local if empty
if [ -d "/home/coder/.local-seed" ]; then
    PROVIDER_BIN="/home/coder/.local/bin/${POWERCODE_COMMAND:-aider}"
    if [ ! -f "${PROVIDER_BIN}" ]; then
        echo "[powercode] seeding .local from image..."
        cp -a --no-preserve=timestamps /home/coder/.local-seed/. /home/coder/.local/
    fi
fi

# ─── 3. Auto-update ──────────────────────────────────────────────────────────
if [ "${POWERCODE_AUTO_UPDATE:-0}" = "1" ]; then
    echo "[powercode] auto-updating provider..."
    if [ -d "${HOME}/.local-seed" ] && command -v "${POWERCODE_COMMAND:-claude}" >/dev/null 2>&1; then
        "${POWERCODE_COMMAND:-claude}" update 2>&1 || true
    elif [ -d "/usr/local/share/npm-global-seed" ]; then
        npm update -g "${POWERCODE_COMMAND:-claude}" 2>&1 || true
    elif [ -d "/home/coder/.local-seed" ]; then
        pip install --upgrade --user "${POWERCODE_COMMAND:-aider}" 2>&1 || true
    fi
fi

# ─── 4. Firewall ─────────────────────────────────────────────────────────────
if [ "${POWERCODE_FIREWALL_DISABLED:-0}" = "1" ]; then
    echo "[powercode] firewall disabled"
else
    echo "[powercode] initializing firewall..."
    sudo /usr/local/bin/init-firewall.sh || echo "[powercode] warning: firewall init failed"
fi

# ─── 5. RTK ──────────────────────────────────────────────────────────────────
if [ "${POWERCODE_RTK_DISABLED:-0}" = "1" ]; then
    echo "[powercode] RTK disabled — removing hooks"
    find /home -name ".claude" -type d 2>/dev/null | while read -r dir; do
        rm -f "${dir}/hooks/"*.sh 2>/dev/null || true
    done
    if [ -f "/home/node/.claude/settings.json" ]; then
        jq 'del(.hooks)' /home/node/.claude/settings.json > /tmp/settings.json \
            && mv /tmp/settings.json /home/node/.claude/settings.json || true
    fi
fi

# ─── 6. Execute ──────────────────────────────────────────────────────────────
exec "$@"
