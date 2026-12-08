package main

import "unsafe"

func unsafePtr(b []byte) unsafe.Pointer { return unsafe.Pointer(&b[0]) }

// rtnetlink multicast groups (linux/rtnetlink.h); package syscall does not export them
const (
	rtmgrpLink       = 0x1
	rtmgrpIPv4Ifaddr = 0x10
)
