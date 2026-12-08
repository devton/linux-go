# General gotchas

## Kernel and /proc
- Counters go back to zero (interface recreated, reboot, 32-bit wrap on old `/proc/net/dev`). Always `Delta`.
- Reading `/proc/<pid>/*` is a race: the process can vanish between listing and opening. `ENOENT` and `ESRCH` are normal.
- `/proc/mounts` repeats mount points (bind, overlay): deduplicate by path.
- `/dev/kmsg`: each `read` returns one record; `EPIPE` when the ring overwrote what you had not read (keep reading).
- conntrack without `net.netfilter.nf_conntrack_acct=1` counts connections with zero bytes; put it in `/etc/sysctl.d/` so it survives a reboot.

## Netlink
- An event burst overflows the buffer (ENOBUFS) and the socket stops delivering. MB-sized buffer, `NoENOBUFS` where available, a reader that never blocks, a loop that reopens.
- An IPv4-mapped IPv6 address does not match an IPv4 prefix: `netip.Addr.Unmap()`.
- Flow ids are reused: the per-id map must be cleaned on DESTROY and on dump.

## Logs
- `copytruncate` rotation keeps the inode: detect it by the smaller size.
- A rotated file that gets compressed disappears from its path: finish reading before the `rename` becomes `.gz` (read every second).
- Time zones: classic syslog and many daemons write local time without a zone; RFC3339 carries one; journald is UTC microseconds.
- The log path may live in the service's own config (e.g. OpenVPN `log`/`log-append`), not in a fixed place.

## Commands
- Without `LANG=C` the output changes language (and decimal separator) and the parser breaks.
- `systemctl show` for several units: blocks separated by a blank line; a missing unit comes back as `LoadState=not-found`.
- Legacy iptables and iptables-nft coexist and show different rules.
- `ping` needs `CAP_NET_RAW` or `net.ipv4.ping_group_range`; as a web server user it usually fails.

## Distributions
- `ID_LIKE` can hold several words; test all of them.
- Same package, different path and user (Apache: `wwwrun`, `www-data`, `apache`, `http`).
- openSUSE Leap 16 moved to NetworkManager and SELinux by default on fresh installs; a machine upgraded from 15.x may still run wicked and AppArmor.
- Alpine has no systemd: no `systemctl`, `journalctl` or systemd D-Bus.

## Go
- `CGO_ENABLED=0` breaks cgo-dependent packages only at build time: run the static build in CI.
- `//go:embed` fails if the folder does not exist: create an empty one in tests.
- `bufio.Scanner` caps lines at 64 KB by default: raise it with `Buffer`.
