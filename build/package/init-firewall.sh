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

# ─── Base allow rules (before DROP policy) ──────────────────────────────────
# Allow loopback
iptables -A INPUT  -i lo -j ACCEPT
iptables -A OUTPUT -o lo -j ACCEPT

# Allow established/related
iptables -A INPUT  -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
iptables -A OUTPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT

# Allow DNS (UDP + TCP) — needed before DROP policy for domain resolution below
iptables -A OUTPUT -p udp --dport 53 -j ACCEPT
iptables -A OUTPUT -p tcp --dport 53 -j ACCEPT

# Allow SSH outbound
iptables -A OUTPUT -p tcp --dport 22 -j ACCEPT

# ─── Create ipset (hash:net supports both individual IPs and CIDRs) ──────────
ipset destroy allowed-domains 2>/dev/null || true
ipset create allowed-domains hash:net

# ─── Resolve a domain against multiple DNS servers for CDN IP coverage ───────
# CDNs (including Cloudflare used by Anthropic) use DNS-based load balancing
# and may return different IPs per resolver. Query three resolvers to maximise
# the set of whitelisted IPs.
resolve_domain() {
    local domain="$1"
    { dig +short                 "${domain}" A 2>/dev/null
      dig +short "@8.8.8.8"     "${domain}" A 2>/dev/null
      dig +short "@1.1.1.1"     "${domain}" A 2>/dev/null
    } | grep -E '^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$' | sort -u
}

# ─── Fetch GitHub meta IPs (CIDRs — requires hash:net) ──────────────────────
echo "[firewall] fetching GitHub meta IPs..."
GITHUB_IPS=$(curl -sf --max-time 10 https://api.github.com/meta 2>/dev/null \
    | grep -oE '"[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+(/[0-9]+)?"' \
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
    "sentry.io"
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

# Deduplicate domain list
mapfile -t ALL_DOMAINS < <(printf '%s\n' "${ALL_DOMAINS[@]}" | sort -u)

# ─── Resolve all domains and add IPs to ipset ───────────────────────────────
echo "[firewall] resolving ${#ALL_DOMAINS[@]} domains (3 resolvers each)..."
for domain in "${ALL_DOMAINS[@]}"; do
    [ -z "${domain}" ] && continue
    while IFS= read -r ip; do
        ipset add allowed-domains "${ip}" 2>/dev/null || true
    done < <(resolve_domain "${domain}")
done

# ─── Set default policies ────────────────────────────────────────────────────
iptables -P INPUT   DROP
iptables -P OUTPUT  DROP
iptables -P FORWARD DROP

# Allow traffic to whitelisted IPs
iptables -A OUTPUT -m set --match-set allowed-domains dst -p tcp -j ACCEPT
iptables -A OUTPUT -m set --match-set allowed-domains dst -p udp -j ACCEPT

# Allow Docker DNS
iptables -A OUTPUT -d 127.0.0.11/32 -j ACCEPT

# REJECT remaining OUTPUT with icmp-port-unreachable
iptables -A OUTPUT -j REJECT --reject-with icmp-port-unreachable

# ─── Verify ──────────────────────────────────────────────────────────────────
echo "[firewall] verifying rules..."

check_domain() {
    local label="$1" domain="$2"
    local ip
    ip=$(dig +short "${domain}" A 2>/dev/null | grep -E '^[0-9]+\.' | head -1 || true)
    if [ -z "${ip}" ]; then
        echo "[firewall] ⚠ ${label}: DNS resolution failed"
        return
    fi
    if ipset test allowed-domains "${ip}" 2>/dev/null; then
        echo "[firewall] ✓ ${label} (${ip}) is allowed"
    else
        echo "[firewall] ⚠ ${label} (${ip}) not in ipset — adding now"
        ipset add allowed-domains "${ip}" 2>/dev/null || true
    fi
}

check_domain "api.anthropic.com" "api.anthropic.com"
check_domain "api.github.com"    "api.github.com"

echo "[firewall] initialized successfully"
