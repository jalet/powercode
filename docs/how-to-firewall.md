# Manage the firewall

The firewall restricts outbound traffic from the container to a per-provider allowlist. This guide covers how to whitelist additional domains, diagnose blocked connections, and disable the firewall when needed.

## How it works

When the container starts, `init-firewall.sh` runs as root (via sudoers) and:

1. Flushes iptables rules, preserving Docker's internal DNS
2. Creates an ipset (`allowed-domains`) populated by resolving the allowlist domains via `dig`
3. Fetches GitHub's published IP ranges from `api.github.com/meta` and adds them directly
4. Sets the default OUTPUT policy to DROP
5. Allows outbound traffic only to IPs in the ipset, plus DNS (UDP/TCP 53) and SSH (TCP 22)

The default allowlist includes:
- Provider API endpoints (e.g., `api.anthropic.com` for claude)
- npm registry and GitHub (for package operations)
- crates.io (for RTK compilation)

All other outbound connections are rejected with `ICMP port unreachable`.

## Whitelist extra domains

Add domains to `extra_domains` in your `powercode.toml`:

```toml
[firewall]
enabled = true
extra_domains = ["pypi.org", "files.pythonhosted.org"]
```

These are passed to `init-firewall.sh` as a comma-separated list and resolved at container startup. Changes take effect the next time you run `powercode run`.

For aider or other Python-based tools that need package installs:

```toml
[firewall]
enabled = true
extra_domains = [
  "pypi.org",
  "files.pythonhosted.org",
  "pythonhosted.org",
]
```

For projects that fetch from a private npm registry:

```toml
[firewall]
extra_domains = ["npm.corp.example.com"]
```

## Diagnose a blocked connection

If a tool inside the container fails to reach a host, open a shell in the running container and test manually:

```bash
# From your host, in a second terminal:
powercode shell myapp

# Inside the container:
curl -v https://example.com
```

A blocked connection produces:

```
curl: (7) Failed to connect to example.com port 443 after 0 ms: Connection refused
```

Check what IP the domain resolves to:

```bash
dig +short example.com A
```

Then verify whether that IP is in the allowset:

```bash
sudo ipset list allowed-domains | grep <ip>
```

If the IP isn't there, add the domain to `extra_domains` and restart the container.

## Disable the firewall

For debugging or when running in an already-isolated environment:

```bash
powercode run --firewall=false
```

Or permanently in `powercode.toml`:

```toml
[firewall]
enabled = false
```

When the firewall is disabled, the container runs without `NET_ADMIN` and `NET_RAW` capabilities and has unrestricted outbound access.

> **Warning:** Disabling the firewall allows the agent to reach any host. Only do this in a trusted network or when you've verified the agent's behaviour.

## Troubleshooting

**`init-firewall.sh` fails silently and the container still starts**

The firewall init script warns on failure but doesn't abort the container. Check what happened:

```bash
powercode shell myapp
sudo /usr/local/bin/init-firewall.sh
```

Run it directly to see the full error output.

**DNS stops working inside the container after the firewall initializes**

Docker's internal DNS resolver runs at `127.0.0.11`. The firewall script preserves its iptables DNAT rule, but if it's been flushed by another process, DNS breaks. Restart the container — the firewall re-runs on each start.

**A domain resolves to a CDN with rotating IPs**

The allowset is populated once at startup by resolving each domain. If the CDN rotates IPs after startup, new IPs won't be in the set and connections fail. The container needs to be restarted to re-resolve. If this is frequent, consider whether the domain is on a CDN and add its stable origin IPs to `extra_domains` manually.
