// journal: follows journald without cgo by reading `journalctl -o json -f` (go-systemd/sdjournal needs cgo + libsystemd).
// Resumes where it stopped through the cursor (__CURSOR), written atomically.
// Usage: journal [-unit sshd.service] [-cursor /var/lib/my-collector/journal.cursor]
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/devton/linux-go/examples/lx"
)

func main() {
	unit := flag.String("unit", "", "only this unit")
	cursorFile := flag.String("cursor", "", "cursor file (empty = start now)")
	flag.Parse()
	for {
		args := []string{"-o", "json", "-f", "--no-pager", "-q"}
		if *unit != "" {
			args = append(args, "-u", *unit)
		}
		if *cursorFile != "" {
			if b, err := os.ReadFile(*cursorFile); err == nil && len(b) > 0 {
				args = append(args, "--after-cursor", string(b))
			} else {
				args = append(args, "-n", "0")
			}
		} else {
			args = append(args, "-n", "0")
		}
		cmd := exec.Command("journalctl", args...)
		cmd.Env = []string{"LANG=C", "PATH=/usr/bin:/bin", "SYSTEMD_COLORS=0"}
		out, err := cmd.StdoutPipe()
		if err != nil {
			log.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			log.Printf("journalctl: %v; retrying in 5 s", err)
			time.Sleep(5 * time.Second)
			continue
		}
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 64<<10), 4<<20) // large messages exist
		n := 0
		for sc.Scan() {
			var e map[string]any
			if json.Unmarshal(sc.Bytes(), &e) != nil {
				continue
			}
			us, _ := strconv.ParseInt(str(e["__REALTIME_TIMESTAMP"]), 10, 64)
			fmt.Printf("%s %s[%s] p%s %s\n", time.UnixMicro(us).Format(time.RFC3339), str(e["SYSLOG_IDENTIFIER"]), str(e["_PID"]), str(e["PRIORITY"]), str(e["MESSAGE"]))
			if n++; *cursorFile != "" && n%100 == 0 {
				_ = lx.WriteAtomic(*cursorFile, []byte(str(e["__CURSOR"])), 0o600)
			}
		}
		_ = cmd.Wait()
		log.Printf("journalctl exited; reopening")
		time.Sleep(2 * time.Second)
	}
}

// MESSAGE may arrive as a byte array when it is not valid UTF-8.
func str(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []any:
		b := make([]byte, 0, len(x))
		for _, c := range x {
			if f, ok := c.(float64); ok {
				b = append(b, byte(f))
			}
		}
		return string(b)
	}
	return ""
}
