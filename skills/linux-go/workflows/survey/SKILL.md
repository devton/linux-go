id: linux-go.workflow.survey

# survey

## Goal
Know which Linux the host is and where each requested piece of data can be read, before writing code.

## Scope
- Applies to: any new host or image (VM, bare metal, container).
- Does not cover: writing the reader ([read](../read/SKILL.md), [stream](../stream/SKILL.md)).

## Triggers
- Requests: "what machine is this", "what can we collect here", "it will run on <distribution>".

## Inputs
- Read access to the host (shell or copied files); the list of data wanted.

## Invariants
- Rules 1, 11 and 12 of [SKILL.md](../../SKILL.md#rules-testable).
- Read-only commands; never install packages on the host to find out.

## Procedure
1. Run the [host-survey](../../../../docs/runbooks/host-survey.md) runbook (or the compiled `examples/cmd/osinfo`).
2. For each piece of data, pick the lowest rung of the ladder in [SKILL.md](../../SKILL.md) that answers, and note the source from [sources](../../reference/sources.md).
3. Check the real path against [distros](../../reference/distros.md); note where it differs.
4. Copy samples (log lines, `/proc` files) into `testdata/`, replacing IPs, users and host names with example values (192.0.2.0/24, `user1`, `host1`).
5. List the privilege for each source from [privileges](../../reference/privileges.md).

## Outputs
- Table data → source → kind (state/event) → path on this host → privilege; anonymised fixtures.

## Review gate
- [ ] Every piece of data has a chosen source and a justified rung.
- [ ] Fixtures hold no real data.

## References
- [SKILL.md](../../SKILL.md), [sources](../../reference/sources.md), [distros](../../reference/distros.md), [privileges](../../reference/privileges.md)
