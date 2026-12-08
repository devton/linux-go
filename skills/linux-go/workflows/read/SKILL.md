id: linux-go.workflow.read

# read

## Goal
Write a state reader (polling) from `/proc`, `/sys`, a config file or a command, tested with fixtures.

## Scope
- Applies to: CPU, memory, disks, interfaces, routes, sockets, processes, services, firewall rules, configs.
- Does not cover: data that only exists as events ([stream](../stream/SKILL.md)).

## Triggers
- Requests: "how much", "what is the state", "list of", "rate of".

## Inputs
- Output of [survey](../survey/SKILL.md): source, path, fixture.

## Invariants
- Rules 2 to 7 and 10 of [SKILL.md](../../SKILL.md#rules-testable).
- Pure read in its own function (`ReadX() (T, error)`), no global state, testable with `Root = "testdata"`.
- Rates through `Delta` and measured time ([go-patterns](../../reference/go-patterns.md#polling-state)).
- A justified sampling interval (5 s for rates, 30 to 60 s for expensive data, a cache for slow commands).

## Procedure
1. Write `ReadX` reading through `lx.P(...)`; skip headers by count and validate the column count.
2. Test with the survey fixture and with a truncated file.
3. For commands, use JSON output when available and the shape in [go-patterns](../../reference/go-patterns.md#external-commands).
4. Polling loop with a previous-values map, cleanup of vanished items and a cap.
5. Expose the latest value and the source's error in the health state.
6. Go to [review](../review/SKILL.md).

## Outputs
- Read function, test, polling loop; a new line in [sources](../../reference/sources.md) if the source was missing.

## Review gate
- [ ] Tests pass with the fixture and with broken input.
- [ ] No absolute path without the root prefix.
- [ ] Rates use measured time.

## References
- [SKILL.md](../../SKILL.md), [go-patterns](../../reference/go-patterns.md), [sources](../../reference/sources.md), example `examples/cmd/netdev`
