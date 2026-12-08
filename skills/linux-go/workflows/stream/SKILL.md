id: linux-go.workflow.stream

# stream

## Goal
Write an event reader (netlink, log, journald, inotify, audit, eBPF) that misses nothing, never grows without a cap and recovers on its own.

## Scope
- Applies to: connections, links and addresses, log files, journald, file changes, audit, eBPF tracing.
- Does not cover: state you can ask for at any time ([read](../read/SKILL.md)).

## Triggers
- Requests: "when it happens", "every connection", "every login", "follow the log", "real time".

## Inputs
- Output of [survey](../survey/SKILL.md); expected volume (events per second at peak).

## Invariants
- Rules 5, 6, 8 and 9 of [SKILL.md](../../SKILL.md#rules-testable).
- Pick on the ladder: log/journald → netlink → audit multicast → eBPF/fanotify (these last two only with the owner's approval).
- Large buffer and a reader that never waits on processing; a loop that reopens.
- Events backed by state (connections, processes) combine subscription + periodic dump ([go-patterns](../../reference/go-patterns.md#subscription-event)).
- Logs: `lx.Follow` with rotation; journald: cursor saved atomically.

## Procedure
1. Write the parser for one event as a pure function and test it with real anonymised lines (valid and invalid).
2. Build the subscriber on the shape of `examples/cmd/linkwatch` (netlink), `examples/cmd/journal` (journald) or `lx.Follow` (files).
3. If there is state: periodic dump + per-id map, cleaned when the object ends and on dump.
4. Aggregate (per source, per hour) with caps; keep only the last N raw events.
5. Load test: create a burst (e.g. `for i in $(seq 1 5000); do logger x; done` or many short connections) and check that nothing stalls and that errors, if any, reopen.
6. Go to [review](../review/SKILL.md).

## Outputs
- Subscriber, parser, tests, a note on the volume it handles.

## Review gate
- [ ] Reopens on its own after an error (test by killing the socket or `journalctl`).
- [ ] A burst neither crashes it nor blows memory.
- [ ] Log rotation loses no line (test like `TestFollowRotation`).

## References
- [SKILL.md](../../SKILL.md), [go-patterns](../../reference/go-patterns.md), [libraries](../../reference/libraries.md), [gotchas](../../reference/gotchas.md#netlink)
