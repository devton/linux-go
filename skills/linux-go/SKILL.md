---
name: linux-go
description: How to read the parts of a Linux system (network, conntrack, processes, disks, logs, journald, services, firewall, audit, eBPF) from Go, on openSUSE and other distributions. Use it to write or review any Go collector, agent or exporter that observes a Linux host, or to port one to another distribution.
---

# linux-go

Abstract on purpose: no rule here belongs to a product. It applies to monitoring agents, security collectors, exporters and local dashboards alike.

## The question that decides everything

"Is this data a **state** (I can ask for it whenever I want) or an **event** (it happens and is gone)?"
- State → [read](workflows/read/SKILL.md): read it periodically, keep the difference.
- Event → [stream](workflows/stream/SKILL.md): subscribe and never miss one; almost always pair it with a periodic dump to close the books.

## Source ladder (use the first rung that answers)

1. Kernel files: `/proc`, `/sys`, `/proc/sys`. Cheap, stable, no dependency.
2. Userland config or state files (`/etc/...`, `/var/lib/...`). Paths change per distribution: [distros](reference/distros.md).
3. A log followed like `tail -F`, or journald.
4. Netlink (rtnetlink, conntrack, nflog, sock_diag, audit, genetlink).
5. A local socket or API of a service (systemd D-Bus, an agent's socket, HTTP on loopback).
6. An external command (`ip -j`, `ss -H`, `iptables -S`, `nft -j`, `systemctl show`) with machine-readable output.
7. eBPF, fanotify, auditd with a new rule: only when nothing above answers, because they need high privilege and change the host kernel's behaviour.

Full map per domain: [reference/sources.md](reference/sources.md).

## Orchestrator

1. Classify the request with [reference/routing-matrix.md](reference/routing-matrix.md).
2. If you do not know the host, run [survey](workflows/survey/SKILL.md) first.
3. Load only the chosen contract and the references it cites.
4. Close with [review](workflows/review/SKILL.md).

## Command routing (router-only)

Invocation: `/linux-go <cmd>`. If the agent does not parse subcommands, take `<cmd>` from the message.

| cmd | contract |
|---|---|
| `survey` | [workflows/survey/SKILL.md](workflows/survey/SKILL.md) |
| `read` | [workflows/read/SKILL.md](workflows/read/SKILL.md) |
| `stream` | [workflows/stream/SKILL.md](workflows/stream/SKILL.md) |
| `distro` | [workflows/distro/SKILL.md](workflows/distro/SKILL.md) |
| `ship` | [workflows/ship/SKILL.md](workflows/ship/SKILL.md) |
| `review` | [workflows/review/SKILL.md](workflows/review/SKILL.md) |

No aliases outside this table.

## Rules (testable)

1. Observing is not touching: the reader never writes to `/proc/sys`, firewall rules, units or host config. If a command has a write mode, only its read mode appears in the code.
2. Every absolute path goes through a root prefix (`lx.P("/proc/net/dev")`): that is how tests read fixtures and how a container reads the host mounted at `/host`.
3. Every parser has a test with a real (anonymised) fixture from at least one distribution, one valid line and one invalid line.
4. Accumulating counters become differences through a `Delta` that accepts a reset to zero; rate = difference / measured time, never / nominal interval.
5. Every structure that grows has a numeric cap and a time-based cut.
6. A failing source logs one line, exposes the error in the health state and retries; the process does not die.
7. External commands: `exec.Command` with fixed arguments, `Env` with `LANG=C` and a fixed `PATH`, a timeout; never `sh -c`, never outside text in an argument. Prefer JSON output (`ip -j`, `nft -j`, `journalctl -o json`).
8. Least privilege: one capability per source ([privileges](reference/privileges.md)), not full root; no `sudo` inside the program.
9. Static binary with `CGO_ENABLED=0`. A library that needs cgo (e.g. `sdjournal`) only with a written reason; almost everything has a cgo-free path ([libraries](reference/libraries.md)).
10. On-disk state: atomic write (`.tmp` + `rename`) and a format that tolerates new fields.
11. Detect the distribution through `/etc/os-release` (`ID`, then `ID_LIKE`) and everything else by path existence, never by host name or a hard-coded release.
12. No real host data (IP, user, host name, token) in fixtures, tests, docs or screenshots.

## References

- [sources](reference/sources.md), [distros](reference/distros.md), [go-patterns](reference/go-patterns.md), [libraries](reference/libraries.md), [privileges](reference/privileges.md), [gotchas](reference/gotchas.md)
- [routing-matrix](reference/routing-matrix.md), [role-contracts](reference/role-contracts.md)
- [docs/runbooks/agent-role-system.md](../../docs/runbooks/agent-role-system.md), [docs/runbooks/host-survey.md](../../docs/runbooks/host-survey.md)
- Examples that compile: [examples/](../../examples/)
