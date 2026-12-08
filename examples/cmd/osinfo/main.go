// osinfo: tells which Linux this is and where to read each thing on it. First step of any collector.
// Usage: osinfo [-root /host]
package main

import (
	"encoding/json"
	"flag"
	"os"

	"github.com/devton/linux-go/examples/lx"
)

func main() {
	flag.StringVar(&lx.Root, "root", "/", "prefix of the host / (container or fixture)")
	flag.Parse()
	e := json.NewEncoder(os.Stdout)
	e.SetIndent("", "  ")
	_ = e.Encode(lx.Detect())
}
