package lx

import (
	"os"
	"strings"
)

// Host describes what matters to know WHERE to read: family, init, logging, firewall, network, LSM.
type Host struct {
	ID, Like, Version, Pretty string
	Family                    string // suse | debian | rhel | alpine | arch | other
	Init                      string // systemd | openrc | other
	Journald, Syslog          bool
	Firewall                  []string // firewalld, nftables, iptables-legacy, iptables-nft, ufw
	Network                   string   // NetworkManager | wicked | netplan | systemd-networkd | ifupdown | other
	LSM                       string   // contents of /sys/kernel/security/lsm
}

func exists(abs string) bool { _, err := os.Stat(P(abs)); return err == nil }

// family checks ID, then ID_LIKE (openSUSE: ID=opensuse-leap, ID_LIKE="suse opensuse").
func family(id, like string) string {
	for _, s := range append([]string{id}, strings.Fields(like)...) {
		switch {
		case strings.HasPrefix(s, "opensuse"), s == "suse", s == "sles", s == "sled":
			return "suse"
		case s == "debian", s == "ubuntu":
			return "debian"
		case s == "rhel", s == "fedora", s == "centos", s == "rocky", s == "almalinux", s == "ol":
			return "rhel"
		case s == "alpine":
			return "alpine"
		case s == "arch":
			return "arch"
		}
	}
	return "other"
}

func Detect() Host {
	o := KV("/etc/os-release")
	if len(o) == 0 {
		o = KV("/usr/lib/os-release")
	}
	h := Host{ID: o["ID"], Like: o["ID_LIKE"], Version: o["VERSION_ID"], Pretty: o["PRETTY_NAME"]}
	h.Family = family(h.ID, h.Like)
	switch {
	case exists("/run/systemd/system"):
		h.Init = "systemd"
	case exists("/run/openrc") || exists("/sbin/openrc"):
		h.Init = "openrc"
	default:
		h.Init = "other"
	}
	h.Journald = exists("/run/systemd/journal") || exists("/var/log/journal")
	h.Syslog = exists("/var/log/messages") || exists("/var/log/syslog")
	if exists("/etc/firewalld") {
		h.Firewall = append(h.Firewall, "firewalld")
	}
	if exists("/etc/nftables.conf") || exists("/etc/sysconfig/nftables.conf") {
		h.Firewall = append(h.Firewall, "nftables")
	}
	if exists("/etc/ufw") {
		h.Firewall = append(h.Firewall, "ufw")
	}
	if l, err := os.Readlink(P("/etc/alternatives/iptables")); err == nil {
		if strings.Contains(l, "legacy") {
			h.Firewall = append(h.Firewall, "iptables-legacy")
		} else if strings.Contains(l, "nft") {
			h.Firewall = append(h.Firewall, "iptables-nft")
		}
	}
	switch {
	case exists("/etc/netplan"):
		h.Network = "netplan"
	case exists("/etc/wicked") && exists("/etc/sysconfig/network/ifcfg-lo"):
		h.Network = "wicked"
	case exists("/etc/NetworkManager"):
		h.Network = "NetworkManager"
	case exists("/etc/systemd/network") && exists("/run/systemd/netif"):
		h.Network = "systemd-networkd"
	case exists("/etc/network/interfaces"):
		h.Network = "ifupdown"
	default:
		h.Network = "other"
	}
	if b, err := os.ReadFile(P("/sys/kernel/security/lsm")); err == nil {
		h.LSM = strings.TrimSpace(string(b))
	}
	return h
}
