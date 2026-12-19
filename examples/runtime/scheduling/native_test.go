//go:build go1.25

package main

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

var defaultChild = flag.Bool("book-default-procs", false, "isolated default policy check")

func TestDefaultPolicy(t *testing.T) {
	if *defaultChild {
		runtime.GOMAXPROCS(1)
		if runtime.GOMAXPROCS(0) != 1 {
			t.Fatal("explicit setting not observed")
		}
		runtime.SetDefaultGOMAXPROCS()
		if runtime.GOMAXPROCS(0) < 1 {
			t.Fatal("invalid default")
		}
		return
	}
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, p, "-book-default-procs", "-test.run=^TestDefaultPolicy$")
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
}
