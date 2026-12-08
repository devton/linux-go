id: linux-go.workflow.distro

# distro

## Goal
Make a reader that works on one distribution work on another (or on a new release), without `if hostname`.

## Scope
- Applies to: config and log paths, service commands, firewall, LSM, init.
- Does not cover: reader logic that does not depend on the distribution.

## Triggers
- Requests: "run it on Debian/Ubuntu/RHEL/Alpine/Arch", "we upgraded to Leap 16".

## Inputs
- The current reader; a [survey](../survey/SKILL.md) of the new host.

## Invariants
- Rules 2, 3 and 11 of [SKILL.md](../../SKILL.md#rules-testable).
- Decide by path existence and by family (`lx.Detect()`), with an ordered list of candidates: `[]string{"/etc/dhcpd.conf", "/etc/dhcp/dhcpd.conf"}`.
- Every path can be overridden by a flag.
- One fixture per family in `testdata/<family>/`.

## Procedure
1. Compare the new survey with [distros](../../reference/distros.md) and with the current distribution.
2. Replace fixed paths with candidate lists; the first that exists wins.
3. Different init (OpenRC): another source for service state; no journald: `lx.Follow` on the syslog file.
4. LSM: if SELinux/AppArmor denies, document the policy needed instead of asking for root.
5. Run the tests with every family fixture.
6. Update [distros](../../reference/distros.md) with what the host showed and go to [review](../review/SKILL.md).

## Outputs
- Reader with candidates and flags, fixtures per family, updated `distros.md`.

## Review gate
- [ ] Tests pass with every family in `testdata/`.
- [ ] No decision by host name, IP or hard-coded release.

## References
- [SKILL.md](../../SKILL.md), [distros](../../reference/distros.md), [privileges](../../reference/privileges.md)
