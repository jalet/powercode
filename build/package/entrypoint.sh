#!/usr/bin/env bash
set -e

# ─── 1. API key from secret file ─────────────────────────────────────────────
if [ -n "${POWERCODE_SECRET_FILE:-}" ] && [ -f "${POWERCODE_SECRET_FILE}" ]; then
    ANTHROPIC_API_KEY=$(cat "${POWERCODE_SECRET_FILE}")
    export ANTHROPIC_API_KEY
    unset POWERCODE_SECRET_FILE
fi

# ─── 2. Seed persistent volume ───────────────────────────────────────────────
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

# ─── 3. Restore Claude config if missing ─────────────────────────────────────
# .claude.json lives in $HOME (homeDir volume), but .claude/ backups live on
# the separate dataDir volume. Restore the latest backup if config is gone.
if [ ! -f "${HOME}/.claude.json" ]; then
    LATEST_BACKUP=$(find "${HOME}/.claude/backups" -maxdepth 1 -name '.claude.json.backup.*' -printf '%T@ %p\n' 2>/dev/null | sort -rn | head -1 | cut -d' ' -f2-)
    if [ -n "${LATEST_BACKUP}" ]; then
        echo "[powercode] restoring Claude config from backup..."
        cp "${LATEST_BACKUP}" "${HOME}/.claude.json"
    fi
fi

# ─── 4. Auto-update ──────────────────────────────────────────────────────────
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

# ─── 5. Firewall ─────────────────────────────────────────────────────────────
if [ "${POWERCODE_FIREWALL_DISABLED:-0}" = "1" ]; then
    echo "[powercode] firewall disabled"
else
    echo "[powercode] initializing firewall..."
    sudo /usr/local/bin/init-firewall.sh || echo "[powercode] warning: firewall init failed"
fi

# ─── 6. RTK ──────────────────────────────────────────────────────────────────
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

# ─── 7. Execute ──────────────────────────────────────────────────────────────
exec "$@"
