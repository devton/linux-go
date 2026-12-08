# linux-go (reading a Linux host from Go)

Product-agnostic knowledge: how to read the parts of a Linux system (kernel, network, processes, logs, services, security) from a Go program, on openSUSE and the other families (Debian/Ubuntu, RHEL/Fedora, Alpine, Arch).

## Start here

[skills/linux-go/SKILL.md](skills/linux-go/SKILL.md): the decision ladder, the rules and command routing (`/linux-go <cmd>`).

## Skills

- Workflows: [survey](skills/linux-go/workflows/survey/SKILL.md), [read](skills/linux-go/workflows/read/SKILL.md), [stream](skills/linux-go/workflows/stream/SKILL.md), [distro](skills/linux-go/workflows/distro/SKILL.md), [ship](skills/linux-go/workflows/ship/SKILL.md), [review](skills/linux-go/workflows/review/SKILL.md)
- References: [sources](skills/linux-go/reference/sources.md), [distros](skills/linux-go/reference/distros.md), [go-patterns](skills/linux-go/reference/go-patterns.md), [libraries](skills/linux-go/reference/libraries.md), [privileges](skills/linux-go/reference/privileges.md), [gotchas](skills/linux-go/reference/gotchas.md), [routing-matrix](skills/linux-go/reference/routing-matrix.md), [role-contracts](skills/linux-go/reference/role-contracts.md)
- Runbooks: [agent-role-system](docs/runbooks/agent-role-system.md), [host-survey](docs/runbooks/host-survey.md)

## Example code

[examples/](examples/) (standard library only, `go test ./...` passes): `lx/` (root prefix for fixtures, delta, key=value files, ring buffer, atomic write, `tail -F`, distro detection), `cmd/osinfo`, `cmd/netdev`, `cmd/follow`, `cmd/linkwatch` (rtnetlink), `cmd/journal` (journald without cgo).
