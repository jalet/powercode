#!/usr/bin/env bash
set -euo pipefail

# Preserve Docker's internal DNS resolver rules before flushing
DOCKER_DNS_RULE=$(iptables -t nat -L OUTPUT --line-numbers -n 2>/dev/null \
    | grep "127.0.0.11" | head -1 || true)

# ─── Flush existing rules ────────────────────────────────────────────────────
iptables -F INPUT   2>/dev/null || true
iptables -F OUTPUT  2>/dev/null || true
iptables -F FORWARD 2>/dev/null || true
iptables -t nat -F  2>/dev/null || true

# Restore Docker DNS redirect
if [ -n "${DOCKER_DNS_RULE}" ]; then
    iptables -t nat -A OUTPUT -d 127.0.0.11/32 -p udp --dport 53 \
        -j DNAT --to-destination 127.0.0.11:53 2>/dev/null || true
    iptables -t nat -A OUTPUT -d 127.0.0.11/32 -p tcp --dport 53 \
        -j DNAT --to-destination 127.0.0.11:53 2>/dev/null || true
fi

# ─── Base allow rules ────────────────────────────────────────────────────────
# Allow loopback
iptables -A INPUT  -i lo -j ACCEPT
iptables -A OUTPUT -o lo -j ACCEPT

# Allow established/related
iptables -A INPUT  -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
iptables -A OUTPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT

# Allow DNS (UDP + TCP)
iptables -A OUTPUT -p udp --dport 53 -j ACCEPT
iptables -A OUTPUT -p tcp --dport 53 -j ACCEPT

# Allow SSH outbound
iptables -A OUTPUT -p tcp --dport 22 -j ACCEPT

# ─── Create ipset for allowed domains ───────────────────────────────────────
ipset destroy allowed-domains 2>/dev/null || true
ipset create allowed-domains hash:ip

# ─── Fetch GitHub meta IPs ──────────────────────────────────────────────────
echo "[firewall] fetching GitHub meta IPs..."
GITHUB_IPS=$(curl -sf --max-time 5 https://api.github.com/meta 2>/dev/null \
    | grep -oE '"[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+/[0-9]+"' \
    | tr -d '"' || true)
for cidr in ${GITHUB_IPS}; do
    ipset add allowed-domains "${cidr}" 2>/dev/null || true
done

# ─── Domain lists ────────────────────────────────────────────────────────────
BASE_DOMAINS=(
    # Anthropic
    "api.anthropic.com"
    "claude.ai"
    "auth.anthropic.com"
    "statsig.anthropic.com"
    # npm
    "registry.npmjs.org"
    "registry.yarnpkg.com"
    # GitHub
    "github.com"
    "raw.githubusercontent.com"
    "objects.githubusercontent.com"
    # crates.io (Rust/RTK)
    "crates.io"
    "static.crates.io"
)

# Merge provider-specific domains
PROVIDER_DOMAIN_LIST=()
if [ -n "${POWERCODE_PROVIDER_DOMAINS:-}" ]; then
    IFS=',' read -ra PROVIDER_DOMAIN_LIST <<< "${POWERCODE_PROVIDER_DOMAINS}"
fi

# Merge extra domains from config
EXTRA_DOMAIN_LIST=()
if [ -n "${POWERCODE_EXTRA_DOMAINS:-}" ]; then
    IFS=',' read -ra EXTRA_DOMAIN_LIST <<< "${POWERCODE_EXTRA_DOMAINS}"
fi

ALL_DOMAINS=("${BASE_DOMAINS[@]}" "${PROVIDER_DOMAIN_LIST[@]}" "${EXTRA_DOMAIN_LIST[@]}")

# ─── Resolve domains and add to ipset ───────────────────────────────────────
echo "[firewall] resolving ${#ALL_DOMAINS[@]} domains..."
for domain in "${ALL_DOMAINS[@]}"; do
    [ -z "${domain}" ] && continue
    IPS=$(dig +short "${domain}" A 2>/dev/null | grep -E '^[0-9]+\.' || true)
    for ip in ${IPS}; do
        ipset add allowed-domains "${ip}" 2>/dev/null || true
    done
done

# ─── Set default policies ────────────────────────────────────────────────────
iptables -P INPUT   DROP
iptables -P OUTPUT  DROP
iptables -P FORWARD DROP

# Re-add base allow rules with DROP policy in effect
iptables -A OUTPUT -m set --match-set allowed-domains dst -p tcp -j ACCEPT
iptables -A OUTPUT -m set --match-set allowed-domains dst -p udp -j ACCEPT

# Allow Docker DNS
iptables -A OUTPUT -d 127.0.0.11/32 -j ACCEPT

# REJECT remaining OUTPUT with icmp-port-unreachable
iptables -A OUTPUT -j REJECT --reject-with icmp-port-unreachable

# ─── Verify ──────────────────────────────────────────────────────────────────
echo "[firewall] verifying rules..."
# Allowed: api.github.com should resolve and be in ipset
GITHUB_IP=$(dig +short api.github.com A 2>/dev/null | grep -E '^[0-9]+\.' | head -1 || true)
if [ -n "${GITHUB_IP}" ]; then
    if ipset test allowed-domains "${GITHUB_IP}" 2>/dev/null; then
        echo "[firewall] ✓ api.github.com (${GITHUB_IP}) is allowed"
    else
        echo "[firewall] ⚠ api.github.com (${GITHUB_IP}) not in ipset (may cause issues)"
    fi
fi

echo "[firewall] initialized successfully"
