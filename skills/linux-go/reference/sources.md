# Source map per domain

"Kind" column: S = state (poll), E = event (subscribe). Privileges in [privileges](privileges.md); libraries in [libraries](libraries.md).

## CPU, memory, system
| Data | Source | Kind | Note |
|---|---|---|---|
| CPU usage | `/proc/stat` line `cpu` | S | two samples; idle = idle + iowait |
| load | `/proc/loadavg` | S | |
| memory | `/proc/meminfo` | S | use `MemAvailable`, not `MemFree` |
| pressure (PSI) | `/proc/pressure/{cpu,memory,io}` | S | kernel ≥ 4.20; best "is it suffering" signal |
| uptime and boot | `/proc/uptime`, `/proc/stat btime` | S | |
| kernel | `uname(2)`, `/proc/sys/kernel/osrelease` | S | |
| hardware | `/sys/class/dmi/id/*`, `/proc/cpuinfo` | S | part of DMI needs root |
| temperature | `/sys/class/hwmon/*/temp*_input`, `/sys/class/thermal` | S | millidegrees |
| kernel messages | `/dev/kmsg` | E | one record per `read`; see gotchas |
| hotplug | netlink `NETLINK_KOBJECT_UEVENT` | E | |

## Processes
| Data | Source | Kind | Note |
|---|---|---|---|
| list and state | `/proc/<pid>/stat`, `status`, `cmdline` | S | `comm` is 15 chars; `cmdline` is `\0`-separated |
| CPU and memory per process | `/proc/<pid>/stat` (utime, stime in ticks), `statm`, `smaps_rollup` | S | ticks = `sysconf(_SC_CLK_TCK)`, nearly always 100 |
| open files and sockets | `/proc/<pid>/fd/*` → `socket:[inode]` joined with `/proc/net/tcp` | S | same owner or `CAP_SYS_PTRACE` |
| cgroup and unit | `/proc/<pid>/cgroup`, `/sys/fs/cgroup/...` | S | cgroup v2: one line `0::/system.slice/x.service` |
| birth and death | netlink connector `PROC_EVENT` or eBPF | E | connector needs `CAP_NET_ADMIN` |

## Disks and files
| Data | Source | Kind | Note |
|---|---|---|---|
| mounts | `/proc/self/mountinfo` (best) or `/proc/mounts` | S | filter by filesystem type |
| space | `statfs(2)` | S | `Bavail` for non-root; `df` rounds up |
| I/O | `/proc/diskstats`, `/sys/block/*/stat` | S | sectors are always 512 bytes |
| file changed | inotify (`fsnotify`) | E | not recursive; limit `fs.inotify.max_user_watches` |
| who touched it | fanotify or auditd | E | high privilege |

## Network
| Data | Source | Kind | Note |
|---|---|---|---|
| bytes per interface | `/proc/net/dev`, `/sys/class/net/<if>/statistics/*` | S | |
| interfaces and addresses | rtnetlink dump, `net.Interfaces()` | S | `operstate` in `/sys/class/net/<if>/operstate` |
| link down, address changed | rtnetlink `RTMGRP_LINK`, `RTMGRP_IPV4_IFADDR` | E | no privilege; example `examples/cmd/linkwatch` |
| routes | rtnetlink, `ip -j route` | S/E | `RTMGRP_IPV4_ROUTE` for events |
| neighbours (ARP) | rtnetlink `RTM_GETNEIGH`, `/proc/net/arp` | S | |
| sockets and ports | `/proc/net/{tcp,tcp6,udp,udp6,unix}` or netlink `sock_diag` | S | addresses in hex, host byte order |
| connections (NAT, firewall) | conntrack over netlink: dump + NEW/DESTROY events | S+E | bytes only with `nf_conntrack_acct=1` |
| marked packets | NFLOG over netlink (rule `-j NFLOG` / `log group`) | E | alternative to `LOG` into syslog |
| kernel counters | `/proc/net/snmp`, `netstat`, `nf_conntrack_count` | S | |
| wifi | nl80211 over genetlink | S/E | |

## Firewall
| Data | Source | Kind | Note |
|---|---|---|---|
| iptables rules | `iptables -S` / `iptables-save` (legacy or nft) | S | see [distros](distros.md#firewall) |
| nftables rules | netlink `NFT` (`google/nftables`) or `nft -j list ruleset` | S | |
| firewalld | D-Bus `org.fedoraproject.FirewallD1` or `firewall-cmd --list-all-zones` | S | a layer on top of nftables |
| rule logs | `LOG` into syslog/journald or NFLOG | E | |

## Services and logs
| Data | Source | Kind | Note |
|---|---|---|---|
| unit state | D-Bus `org.freedesktop.systemd1` or `systemctl show -p ...` | S | `PropertiesChanged` signal for events |
| OpenRC (Alpine) | `rc-status -a`, `/run/openrc/started/` | S | |
| journald | `journalctl -o json -f --after-cursor` | E | no cgo; keep `__CURSOR` |
| syslog files | `tail -F` on `/var/log/...` | E | path per distribution |
| logins | `/var/log/wtmp`, `/run/utmp` (binary `utmp`), `lastlog`; journald `_COMM=sshd` | S/E | wtmp records are 384 bytes on x86_64 |
| installed packages | `rpm -qa --qf`, `/var/lib/dpkg/status`, `/lib/apk/db/installed`, `/var/lib/pacman/local` | S | |

## Security
| Data | Source | Kind | Note |
|---|---|---|---|
| audit | audit netlink (`go-libaudit`) or `/var/log/audit/audit.log` | E | one unicast consumer at a time (auditd); read alongside it through multicast |
| active LSM | `/sys/kernel/security/lsm`, `getenforce`, `/sys/kernel/security/apparmor` | S | |
| SELinux denial | `audit.log` type `AVC` | E | |
| capabilities of a process | `/proc/<pid>/status` `CapEff` | S | hex mask |
| fine tracing (exec, connect, open) | eBPF (`cilium/ebpf`, kprobe/tracepoint/LSM) | E | kernel ≥ 5.8 for `CAP_BPF`; BTF at `/sys/kernel/btf/vmlinux` |
