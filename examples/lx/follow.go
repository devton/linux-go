package lx

import (
	"bufio"
	"context"
	"io"
	"os"
	"syscall"
	"time"
)

// Follow is tail -F: it delivers each complete line, detects rotation (new inode or smaller file),
// finishes the old file before reopening and waits for the file to appear. fromStart=false starts at the end.
func Follow(ctx context.Context, abs string, fromStart bool, fn func(string)) {
	var (
		f    *os.File
		r    *bufio.Reader
		ino  uint64
		off  int64
		part string
	)
	first := true
	open := func() bool {
		nf, err := os.Open(P(abs))
		if err != nil {
			return false
		}
		st, _ := nf.Stat()
		if f != nil {
			f.Close()
		}
		f, r, off = nf, bufio.NewReaderSize(nf, 64<<10), 0
		if s, ok := st.Sys().(*syscall.Stat_t); ok {
			ino = s.Ino
		}
		if first && !fromStart {
			off, _ = f.Seek(0, io.SeekEnd)
			r.Reset(f)
		}
		first = false
		return true
	}
	drain := func() {
		for {
			s, err := r.ReadString('\n')
			off += int64(len(s))
			if n := len(s); n > 0 && s[n-1] == '\n' {
				fn(part + s[:n-1])
				part = ""
			} else {
				part += s
			}
			if err != nil {
				return
			}
		}
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		if f == nil && open() {
			drain()
		}
		select {
		case <-ctx.Done():
			if f != nil {
				f.Close()
			}
			return
		case <-tick.C:
		}
		if f == nil {
			continue
		}
		drain()
		st, err := os.Stat(P(abs))
		if err != nil {
			continue // mid-rotation
		}
		var n uint64
		if s, ok := st.Sys().(*syscall.Stat_t); ok {
			n = s.Ino
		}
		if n != ino || st.Size() < off {
			drain()
			if open() {
				drain()
			}
		}
	}
}
