# Routing matrix

| Request | cmd | Contract |
|---|---|---|
| "what machine is this", "what can I read here", new host | `/linux-go survey` | [survey](../workflows/survey/SKILL.md) |
| CPU, memory, disk, bytes per interface, service state, read a config | `/linux-go read` | [read](../workflows/read/SKILL.md) |
| "tell me when", connections, logs, journald, link down, file changed, audit, eBPF | `/linux-go stream` | [stream](../workflows/stream/SKILL.md) |
| "run it on Debian/RHEL/Alpine", new distribution release | `/linux-go distro` | [distro](../workflows/distro/SKILL.md) |
| build, unit, capabilities, install | `/linux-go ship` | [ship](../workflows/ship/SKILL.md) |
| review before a PR or an install | `/linux-go review` | [review](../workflows/review/SKILL.md) |

Typical order: `survey` → `read`/`stream` → `distro` (if more than one) → `review` → `ship`.
