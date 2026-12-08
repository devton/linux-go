package lx

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestNetDevFixture(t *testing.T) {
	Root = "testdata"
	defer func() { Root = "/" }()
	d, err := ReadNetDev()
	if err != nil {
		t.Fatal(err)
	}
	if d["eth0"].RxBytes != 1000 || d["eth0"].TxBytes != 2000 || d["eth0"].RxDrop != 3 {
		t.Fatalf("eth0: %+v", d["eth0"])
	}
}

func TestDistroFixture(t *testing.T) {
	Root = "testdata"
	defer func() { Root = "/" }()
	h := Detect()
	if h.Family != "suse" || h.Version != "16.0" {
		t.Fatalf("%+v", h)
	}
}

func TestDeltaRing(t *testing.T) {
	if Delta(10, 4) != 6 || Delta(3, 10) != 3 {
		t.Fatal("delta")
	}
	r := NewRing[int](3)
	for i := 1; i <= 5; i++ {
		r.Add(i)
	}
	if got := r.Items(); len(got) != 3 || got[0] != 3 || got[2] != 5 {
		t.Fatal(got)
	}
}

func TestFollowRotation(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "app.log")
	os.WriteFile(p, []byte("a\nb\n"), 0o644)
	var mu sync.Mutex
	var got []string
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go Follow(ctx, p, true, func(s string) { mu.Lock(); got = append(got, s); mu.Unlock() })
	time.Sleep(300 * time.Millisecond)
	f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString("c\n")
	f.Close()
	os.Rename(p, p+".1") // logrotate
	os.WriteFile(p, []byte("d\n"), 0o644)
	time.Sleep(2500 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 4 || got[2] != "c" || got[3] != "d" {
		t.Fatalf("%v", got)
	}
}
