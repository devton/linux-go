# Privilege per source

Give the service only the capabilities of the sources it uses (`AmbientCapabilities` + `CapabilityBoundingSet` in systemd). An LSM (SELinux, AppArmor) can deny even with the capability: the symptom is `EACCES`/`EPERM` with `AVC` or `apparmor="DENIED"` in the log.

| Source | Needs | Note |
|---|---|---|
| `/proc/stat`, `meminfo`, `loadavg`, `/proc/net/dev`, `/sys/class/net` | nothing | |
| `/proc/<pid>/{fd,environ,maps,io}` of another user | `CAP_SYS_PTRACE` | and `hidepid` on the `/proc` mount hides processes |
| rtnetlink (dump and events), basic `sock_diag` | nothing | |
| conntrack (dump and events), NFLOG, nftables over netlink, process connector | `CAP_NET_ADMIN` | |
| legacy `iptables -S` | `CAP_NET_ADMIN` + `CAP_NET_RAW` | and write access to `/run/xtables.lock` |
| root-owned logs in `/var/log` | `CAP_DAC_READ_SEARCH` or the distribution's group (`adm` on Debian) | |
| system-wide journald | group `systemd-journal` (or `adm`/`wheel`) | |
| `/dev/kmsg` with `kernel.dmesg_restrict=1` | `CAP_SYSLOG` | |
| audit (multicast) | `CAP_AUDIT_READ` | changing rules: `CAP_AUDIT_CONTROL` (out of scope for reading) |
| eBPF | `CAP_BPF` + `CAP_PERFMON` (kernel ≥ 5.8; network program types also `CAP_NET_ADMIN`), before that `CAP_SYS_ADMIN` | `kernel.unprivileged_bpf_disabled` |
| fanotify | `CAP_SYS_ADMIN` | |
| systemd D-Bus (read) | nothing | writes go through polkit |
| full DMI | root or `CAP_DAC_READ_SEARCH` | `product_serial`, `board_serial` are 0400 |

## Reference unit (read-only)
```ini
[Service]
CapabilityBoundingSet=CAP_NET_ADMIN CAP_DAC_READ_SEARCH
AmbientCapabilities=CAP_NET_ADMIN CAP_DAC_READ_SEARCH
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
StateDirectory=my-collector
MemoryMax=128M
```
