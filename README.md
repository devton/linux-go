# linux-go

How to read the parts of a Linux system (kernel, network, conntrack, processes, disks, logs, journald, services, firewall, audit, eBPF) from Go, on openSUSE and the other families (Debian/Ubuntu, RHEL/Fedora, Alpine, Arch).

It is written as an agent skill system (an entry skill, workflow contracts, references and runbooks), so a coding agent loads only what the task needs. People can read it the same way.

- Start: [skills/linux-go/SKILL.md](skills/linux-go/SKILL.md) (decision ladder, 12 testable rules, `/linux-go <cmd>` routing)
- Workflows: `survey`, `read` (state), `stream` (events), `distro`, `ship`, `review`
- References: [sources](skills/linux-go/reference/sources.md), [distros](skills/linux-go/reference/distros.md), [go-patterns](skills/linux-go/reference/go-patterns.md), [libraries](skills/linux-go/reference/libraries.md), [privileges](skills/linux-go/reference/privileges.md), [gotchas](skills/linux-go/reference/gotchas.md)
- Examples: [examples/](examples/), standard library only

```bash
cd examples
go test ./...
CGO_ENABLED=0 go build -o bin/ ./cmd/...
./bin/osinfo          # which Linux is this and where to read things
./bin/netdev          # per-interface rates from /proc/net/dev
./bin/linkwatch       # link and address events over rtnetlink
./bin/follow -f /var/log/messages
./bin/journal -unit sshd.service
```
