// netdev: per-interface rate from /proc/net/dev (polling + delta).
package main

import (
	"flag"
	"fmt"
	"sort"
	"time"

	"github.com/devton/linux-go/examples/lx"
)

func main() {
	every := flag.Duration("every", 2*time.Second, "interval")
	n := flag.Int("n", 3, "samples")
	flag.Parse()
	prev, _ := lx.ReadNetDev()
	t0 := time.Now()
	for i := 0; i < *n; i++ {
		time.Sleep(*every)
		cur, err := lx.ReadNetDev()
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		dt := time.Since(t0).Seconds()
		names := make([]string, 0, len(cur))
		for k := range cur {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			p := prev[k]
			c := cur[k]
			fmt.Printf("%-10s rx %10.0f bit/s  tx %10.0f bit/s\n", k, 8*float64(lx.Delta(c.RxBytes, p.RxBytes))/dt, 8*float64(lx.Delta(c.TxBytes, p.TxBytes))/dt)
		}
		prev, t0 = cur, time.Now()
	}
}
