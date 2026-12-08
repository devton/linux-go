# Libraries

Prefer the standard library (`os`, `syscall`, `net`, `net/netip`) and `golang.org/x/sys/unix`. Use an external package only when it saves a whole protocol. Check the current release and its go.mod before adopting.

| For | Package | cgo | Note |
|---|---|---|---|
| typed `/proc` and `/sys` | `github.com/prometheus/procfs` | no | accepts an alternate root (`procfs.NewFS("/host/proc")`) |
| generic netlink | `github.com/mdlayher/netlink`, `.../genetlink` | no | base for most of the ones below |
| rtnetlink | `github.com/jsimonetti/rtnetlink` or `github.com/vishvananda/netlink` | no | vishvananda covers link, addr, route, neigh, xfrm, sock_diag |
| conntrack | `github.com/ti-mo/conntrack` | no | dump, events, `NoENOBUFS` |
| NFLOG | `github.com/florianl/go-nflog` | no | |
| nftables | `github.com/google/nftables` | no | read rules and counters |
| iptables | `github.com/coreos/go-iptables` | no | wraps the binary; for reading, `iptables -S` directly is enough |
| systemd over D-Bus | `github.com/coreos/go-systemd/v22/dbus` + `github.com/godbus/dbus/v5` | no | unit state, signals |
| journald | `journalctl -o json` (subprocess) | no | `go-systemd/sdjournal` reads natively but needs cgo and libsystemd |
| audit | `github.com/elastic/go-libaudit/v2` | no | multicast, so it does not fight auditd |
| eBPF | `github.com/cilium/ebpf` (+ `bpf2go`) | no | C program compiled separately; CO-RE needs BTF |
| files | `github.com/fsnotify/fsnotify`; fanotify in `x/sys/unix` | no | |
| AF_PACKET | `github.com/mdlayher/packet` | no | `gopacket/pcap` needs cgo and libpcap |
| uevent | `github.com/mdlayher/kobject` | no | |
| cross-platform processes | `github.com/shirou/gopsutil` | no | handy but hides cost; for a lean collector, `procfs` |
| MariaDB/MySQL (reading a legacy app's tables) | `github.com/go-sql-driver/mysql` | no | over a unix socket |
