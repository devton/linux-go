# Go patterns

The examples cited are in [examples/](../../../examples/) and build with the standard library.

## Root prefix
`lx.Root` + `lx.P(abs)` on every read. Tests use `Root = "testdata"`, production `/`, containers `/host`. Never `os.ReadFile("/proc/...")` directly.

## Polling (state)
```go
prev, t0 := read(), time.Now()
for range time.Tick(every) {
    cur, t := read(), time.Now()
    rate := float64(lx.Delta(cur.X, prev.X)) / t.Sub(t0).Seconds()
    prev, t0 = cur, t
}
```
- Use measured time, not the ticker's (tickers drift under load).
- An item that disappeared leaves the previous-values map; a new item produces no rate on its first sample.

## Subscription (event)
Shape of `cmd/linkwatch` and `cmd/journal`: an outer loop that opens, subscribes, reads until an error, logs, waits and reopens.
- Large receive buffer (`SO_RCVBUF`, `SetReadBuffer`) and, with `mdlayher/netlink`, `NoENOBUFS`.
- A buffered channel between reader and processing; the reader never waits on processing.
- Events alone miss what existed before you subscribed: pair them with a periodic dump and a per-id map (`flows[id] = last counter`).

## Logs
`lx.Follow` (`tail -F`): new inode or smaller file = rotation; drain the old file before reopening; keep the partial line without `\n`.
journald: `journalctl -o json -f --after-cursor <c>`, `bufio.Scanner` with a 4 MB buffer, write `__CURSOR` atomically every N lines. `MESSAGE` may arrive as a byte array.

## Parsers
- `strings.Fields` for columns; `strings.Cut` for `key: value`; regexes compiled once in a `var`.
- Formats with headers (`/proc/net/dev` has 2 lines, `/proc/net/tcp` has 1): skip by count and validate the column count.
- `/proc/net/tcp` addresses: hex in host byte order (little-endian on x86/ARM): `0100007F:0016` = 127.0.0.1:22.
- Dates: state the time zone. RFC3339 logs carry a zone; classic syslog and many daemons do not (`time.ParseInLocation(..., time.Local)`); journald is UTC microseconds.

## In-memory and on-disk state
- `lx.Ring[T]` for "last N"; capped maps (`if len(m) >= max { return }`) and age-based cleanup.
- Disk: `lx.WriteAtomic`; JSON for small readable things, `encoding/gob` for series (a new field arrives zeroed, a renamed field loses data).
- Fixed-size time series (RRD-style): one ring per resolution (1 min × 1 day, 5 min × 1 week, 1 h × 90 days, 1 day × 2 years).

## External commands
```go
cmd := exec.CommandContext(ctx, "ip", "-j", "route")
cmd.Env = []string{"LANG=C", "PATH=/usr/sbin:/usr/bin:/sbin:/bin"}
out, err := cmd.Output()
```
One call for many items (`systemctl show -p A,B -- u1 u2 u3`) instead of one per item.

## Concurrency
One mutex per group of data; never run a command, network or disk call while holding it; copy and release.

## Serving the result
HTTP on `127.0.0.1` (or a unix socket) with JSON; `/health` reports the state of each source. Exposing it outside is another process's job (a reverse proxy with authentication).
