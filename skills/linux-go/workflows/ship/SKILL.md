id: linux-go.workflow.ship

# ship

## Goal
Deliver the collector as a static binary running as a service, with the least privilege its sources need, and with a way back.

## Scope
- Applies to: build, systemd unit (or OpenRC service), required sysctls, install and rollback.
- Does not cover: exposing the service outside (a reverse proxy with authentication is another component).

## Triggers
- Requests: "build it", "install it", "make it a service", "capability".

## Inputs
- A reviewed commit ([review](../review/SKILL.md)), the target host, the list of sources (for the capabilities).

## Invariants
- Rules 1, 8 and 9 of [SKILL.md](../../SKILL.md#rules-testable).
- `CGO_ENABLED=0 GOOS=linux GOARCH=<amd64|arm64> go build -trimpath -ldflags="-s -w"`; the same binary runs on glibc and musl.
- Unit with `CapabilityBoundingSet` = `AmbientCapabilities` = the union of the sources' capabilities ([privileges](../../reference/privileges.md)), `NoNewPrivileges`, `ProtectSystem=strict`, `StateDirectory`, `MemoryMax`.
- Listens only on loopback or a unix socket.
- Real hosts only with the owner's approval; the previous binary kept as `.prev`.

## Procedure
1. `go vet ./... && go test ./...` and the static build.
2. Write the unit from the template in [privileges](../../reference/privileges.md#reference-unit-read-only) (OpenRC: `command_user` and the supervise-daemon `capabilities=`).
3. Required sysctls in `/etc/sysctl.d/90-<name>.conf` (e.g. `nf_conntrack_acct`).
4. Copy the binary (keeping `.prev`), unit and sysctl; `systemctl daemon-reload && systemctl enable --now <name>`.
5. Check `/health` and the service journal; with an active LSM, look for denials (`ausearch -m avc -ts recent` or `journalctl | grep DENIED`).
6. Rollback: put `.prev` back and `systemctl restart`.

## Outputs
- Binary, unit, sysctl, `/health` output after install.

## Review gate
- [ ] The service starts without root and without capabilities outside the list.
- [ ] No LSM denials.
- [ ] Rollback tested once.

## References
- [SKILL.md](../../SKILL.md), [privileges](../../reference/privileges.md), [gotchas](../../reference/gotchas.md#go)
