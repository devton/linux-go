// linkwatch: kernel interface and address events over rtnetlink, standard library only (syscall).
// Needs no privilege to LISTEN (multicast RTMGRP_LINK and RTMGRP_IPV4_IFADDR).
// Same shape for any netlink family: socket, bind to the group, large buffer, read loop, reopen on error.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	unix "syscall"
)

func main() {
	dur := flag.Duration("for", 0, "stop after (0 = never)")
	flag.Parse()
	if *dur > 0 {
		go func() { time.Sleep(*dur); os.Exit(0) }()
	}
	for {
		if err := watch(); err != nil {
			log.Printf("netlink: %v; reopening in 2 s", err)
			time.Sleep(2 * time.Second)
		}
	}
}

func watch() error {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_ROUTE)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	_ = unix.SetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_RCVBUF, 4<<20)
	// ENOBUFS surfaces as a read error instead of silently killing the socket; the outer loop reopens.
	if err := unix.Bind(fd, &unix.SockaddrNetlink{Family: unix.AF_NETLINK, Groups: rtmgrpLink | rtmgrpIPv4Ifaddr}); err != nil {
		return err
	}
	buf := make([]byte, 1<<16)
	for {
		n, _, err := unix.Recvfrom(fd, buf, 0)
		if err != nil {
			return err
		}
		msgs, err := unix.ParseNetlinkMessage(buf[:n])
		if err != nil {
			continue
		}
		for _, m := range msgs {
			switch m.Header.Type {
			case unix.RTM_NEWLINK, unix.RTM_DELLINK:
				ifi := (*unix.IfInfomsg)(unsafePtr(m.Data))
				up := ifi.Flags&unix.IFF_UP != 0
				name := ""
				if attrs, err := unix.ParseNetlinkRouteAttr(&m); err == nil {
					for _, a := range attrs {
						if a.Attr.Type == unix.IFLA_IFNAME {
							name = cstr(a.Value)
						}
					}
				}
				fmt.Printf("%s link %s idx=%d up=%v\n", kind(m.Header.Type), name, ifi.Index, up)
			case unix.RTM_NEWADDR, unix.RTM_DELADDR:
				ifa := (*unix.IfAddrmsg)(unsafePtr(m.Data))
				if attrs, err := unix.ParseNetlinkRouteAttr(&m); err == nil {
					for _, a := range attrs {
						if a.Attr.Type == unix.IFA_LOCAL && len(a.Value) == 4 {
							fmt.Printf("%s addr %d.%d.%d.%d/%d idx=%d\n", kind(m.Header.Type), a.Value[0], a.Value[1], a.Value[2], a.Value[3], ifa.Prefixlen, ifa.Index)
						}
					}
				}
			}
		}
	}
}

func kind(t uint16) string {
	if t == unix.RTM_DELLINK || t == unix.RTM_DELADDR {
		return "DEL"
	}
	return "NEW"
}

func cstr(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}
