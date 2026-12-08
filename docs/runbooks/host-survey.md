# Runbook: survey a Linux host (read-only)

Paste the output into a working file, never somewhere public: it holds IPs, users and host names. Anonymise before turning it into fixtures.

```bash
# who is it
cat /etc/os-release; uname -r; cat /proc/cmdline
ps -p 1 -o comm=                          # systemd or init (OpenRC)
cat /sys/kernel/security/lsm 2>/dev/null; getenforce 2>/dev/null; aa-status --enabled 2>/dev/null && echo apparmor
# logs
ls /var/log/; journalctl --disk-usage 2>/dev/null; ls /etc/rsyslog.d 2>/dev/null
# network
ip -j -br addr; ip -j route; ls /etc/NetworkManager /etc/netplan /etc/wicked /etc/network 2>/dev/null
# firewall
iptables -V 2>/dev/null; iptables -S 2>/dev/null | head; nft list tables 2>/dev/null; firewall-cmd --state 2>/dev/null
sysctl net.netfilter.nf_conntrack_acct net.netfilter.nf_conntrack_count 2>/dev/null
# services
systemctl list-units --type=service --state=running --no-legend 2>/dev/null || rc-status -a
# kernel and eBPF
ls /sys/kernel/btf/vmlinux 2>/dev/null; sysctl kernel.unprivileged_bpf_disabled kernel.dmesg_restrict
# inotify limits
sysctl fs.inotify.max_user_watches
```

Or build and run the example: `cd examples && CGO_ENABLED=0 go build -o /tmp/osinfo ./cmd/osinfo && scp /tmp/osinfo host:/tmp/ && ssh host /tmp/osinfo`.

Expected output for the next step: the table in the [survey](../../skills/linux-go/workflows/survey/SKILL.md#outputs) workflow.
