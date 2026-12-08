id: linux-go.workflow.review

# review

## Goal
Gate for every collector: tested, statically built, read-only, capped, least privilege, and working on the promised distributions.

## Scope
- Applies to: any diff of a Go reader or collector that observes a Linux host.
- Does not cover: approving an install (the owner's call).

## Triggers
- End of [read](../read/SKILL.md), [stream](../stream/SKILL.md), [distro](../distro/SKILL.md); before [ship](../ship/SKILL.md) or a PR.

## Inputs
- Diff, test output, list of sources and capabilities.

## Invariants
- The 12 rules of [SKILL.md](../../SKILL.md#rules-testable).

## Procedure
1. `go vet ./... && go test ./...` and `CGO_ENABLED=0 go build ./...`.
2. `grep -nE 'os\.(ReadFile|Open)\("/' -r .`: no absolute path without the root prefix.
3. `grep -nE 'exec\.Command|sh", "-c' -r .`: fixed arguments, `Env` set, no `sh -c`.
4. Look for writes to the host: `-A |-I |-D |-F |nft add|nft delete|sysctl -w|WriteFile\("/proc|systemctl (start|stop|restart|enable)`.
5. Every long-lived structure (`map`, `append` on a struct field) has a cap and a time-based cut.
6. The unit's capabilities match [privileges](../../reference/privileges.md) for the sources used.
7. Fixtures hold no real data; one per promised family.
8. References (`sources`, `distros`, `gotchas`) updated with what was learned.

## Outputs
- Checklist filled in on the PR.

## Review gate
- [ ] vet, tests and static build pass.
- [ ] Read-only.
- [ ] Caps in place.
- [ ] Least privilege.
- [ ] Clean fixtures, one per family.

## References
- [SKILL.md](../../SKILL.md), [gotchas](../../reference/gotchas.md), [role-contracts](../../reference/role-contracts.md)
