// Package lx: small, dependency-free pieces for reading a Linux host from Go.
// Every path goes through Root, so tests read fixtures instead of the host.
package lx

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Root prefixes absolute paths ("/" on the host, "testdata" in tests, "/host" in a container with the host / mounted).
var Root = "/"

// P joins Root with an absolute Linux path.
func P(abs string) string { return filepath.Join(Root, abs) }

// Delta of a monotonic counter: if it went back (reset, recreated interface, wrap), count the new value.
func Delta(cur, prev uint64) uint64 {
	if cur >= prev {
		return cur - prev
	}
	return cur
}

// KV reads key=value files like os-release, sysconfig and /etc/default (quotes and comments).
func KV(abs string) map[string]string {
	out := map[string]string{}
	b, err := os.ReadFile(P(abs))
	if err != nil {
		return out
	}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || l[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if uq, err := strconv.Unquote(v); err == nil {
			v = uq
		} else {
			v = strings.Trim(v, `"'`)
		}
		out[strings.TrimSpace(k)] = v
	}
	return out
}

// NetDev: bytes and packets per interface from /proc/net/dev.
type NetDev struct{ RxBytes, RxPackets, RxDrop, TxBytes, TxPackets uint64 }

func ReadNetDev() (map[string]NetDev, error) {
	f, err := os.Open(P("/proc/net/dev"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]NetDev{}
	sc := bufio.NewScanner(f)
	for i := 0; sc.Scan(); i++ {
		if i < 2 { // two header lines
			continue
		}
		name, rest, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		c := strings.Fields(rest)
		if len(c) < 10 {
			continue
		}
		u := func(i int) uint64 { n, _ := strconv.ParseUint(c[i], 10, 64); return n }
		out[strings.TrimSpace(name)] = NetDev{u(0), u(1), u(3), u(8), u(9)}
	}
	return out, sc.Err()
}

// Ring keeps the last N items: every long-lived structure needs a cap.
type Ring[T any] struct {
	buf  []T
	next int
	full bool
}

func NewRing[T any](n int) *Ring[T] { return &Ring[T]{buf: make([]T, n)} }
func (r *Ring[T]) Add(v T) {
	r.buf[r.next] = v
	r.next = (r.next + 1) % len(r.buf)
	if r.next == 0 {
		r.full = true
	}
}

// Items returns oldest to newest.
func (r *Ring[T]) Items() []T {
	if !r.full {
		return append([]T(nil), r.buf[:r.next]...)
	}
	return append(append([]T(nil), r.buf[r.next:]...), r.buf[:r.next]...)
}

// WriteAtomic writes to .tmp and renames: readers never see a half-written file.
func WriteAtomic(path string, b []byte, mode os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
