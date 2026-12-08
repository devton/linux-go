# Where things live in each family

A starting point, not the truth: confirm on the host ([survey](../workflows/survey/SKILL.md)). Detection: `ID` and `ID_LIKE` from `/etc/os-release` (fall back to `/usr/lib/os-release`). openSUSE Leap: `ID="opensuse-leap"`, `ID_LIKE="suse opensuse"`; Tumbleweed: `opensuse-tumbleweed`.

| | openSUSE / SLES | Debian / Ubuntu | RHEL / Fedora / Rocky / Alma | Alpine | Arch |
|---|---|---|---|---|---|
| init | systemd | systemd | systemd | OpenRC | systemd |
| packages | `rpm`/`zypper` | `dpkg`/`apt` | `rpm`/`dnf` | `apk` | `pacman` |
| default logging | journald; `/var/log/messages` only with rsyslog | journald + rsyslog (`/var/log/syslog`, `auth.log`, `kern.log`) | journald + rsyslog (`/var/log/messages`, `secure`) | busybox syslog `/var/log/messages` | journald only |
| network | Leap 16: NetworkManager (wicked not default); Leap 15: wicked (`/etc/sysconfig/network/ifcfg-*`) | Ubuntu: netplan → networkd/NM; Debian: ifupdown (`/etc/network/interfaces`) | NetworkManager (`/etc/NetworkManager/system-connections`) | ifupdown-ng (`/etc/network/interfaces`) | your choice (networkd, NM) |
| firewall | firewalld; plain iptables on custom builds | nftables / ufw; `iptables` points to nft | firewalld over nftables | iptables or nftables (awall) | nftables / iptables |
| LSM | Leap 16 fresh install: SELinux; Leap 15 and upgraded systems: AppArmor | AppArmor | SELinux enforcing | none | none |
| Apache | `apache2`, user `wwwrun`, `/etc/apache2/conf.d`, logs `/var/log/apache2` | `apache2`, `www-data`, `/etc/apache2/sites-enabled` | `httpd`, `apache`, `/etc/httpd/conf.d`, `/var/log/httpd` | `apache2`, `/etc/apache2` | `httpd`, `http` |
| PHP sessions | `/var/lib/php8/sessions` | `/var/lib/php/sessions` | `/var/lib/php/session` | `/var/lib/php*/sessions` or `/tmp` | `/var/lib/php/sessions` |
| ISC dhcpd | `/etc/dhcpd.conf`, leases `/var/lib/dhcp/db/dhcpd.leases` (chroot) | `/etc/dhcp/dhcpd.conf`, `/var/lib/dhcp/dhcpd.leases` | `/etc/dhcp/dhcpd.conf`, `/var/lib/dhcpd/dhcpd.leases` | `/etc/dhcp/dhcpd.conf`, `/var/lib/dhcp/dhcpd.leases` | `/etc/dhcpd.conf`, `/var/lib/dhcp/dhcpd.leases` |
| Squid | `/etc/squid/squid.conf`, `/var/log/squid/access.log` | same | same | same | same |
| service config | `/etc/sysconfig/*` | `/etc/default/*` | `/etc/sysconfig/*` | `/etc/conf.d/*` | `/etc/conf.d/*` (rare) |
| group that reads logs | `root` (use a capability) | `adm` | `root` | `root` | `wheel`/`systemd-journal` |
| libc | glibc | glibc | glibc | musl (a static Go binary runs the same) | glibc |

## Firewall
- `iptables -V` says `(legacy)` or `(nf_tables)`. Rules created by one do not show in the other: read both when in doubt (`iptables-legacy -S`, `iptables-nft -S`).
- firewalld keeps the intent in XML (`/etc/firewalld/zones/*.xml`) and writes table `inet firewalld` into nftables; reading nftables shows the effect, reading firewalld shows the intent.

## Containers
Inside a container the host lives at `/host` (read-only mount), the host's `/proc` only with `--pid=host`, the host network only with `--network=host`. The root prefix from rule 2 of [SKILL.md](../SKILL.md#rules-testable) handles files; netlink and `/proc/net` follow the process's network namespace.
