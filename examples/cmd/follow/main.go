// follow: tail -F of a log, surviving rotation. Usage: follow -f /var/log/messages [-start]
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/devton/linux-go/examples/lx"
)

func main() {
	f := flag.String("f", "/var/log/messages", "file")
	start := flag.Bool("start", false, "read from the start")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	lx.Follow(ctx, *f, *start, func(s string) { fmt.Println(s) })
}
