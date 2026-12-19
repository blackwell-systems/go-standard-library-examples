package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "book-memory-child" {
		if run(os.Stdout) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestGolden(t *testing.T) {
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, p, "book-memory-child").Output()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, want) {
		t.Fatalf("got %q want %q", out, want)
	}
}
func TestMeasurement(t *testing.T) {
	a, b := measure()
	if b.NumForcedGC <= a.NumForcedGC || b.TotalAlloc < a.TotalAlloc || b.Mallocs < a.Mallocs || b.Frees < a.Frees {
		t.Fatal("cumulative measurement decreased")
	}
	if b.HeapInuse < b.HeapAlloc || b.HeapIdle < b.HeapReleased || b.HeapSys != b.HeapInuse+b.HeapIdle {
		t.Fatal("heap accounting mismatch")
	}
}
func TestHistory(t *testing.T) {
	runtime.GC()
	s := history()
	if len(s.Pause) == 0 || len(s.Pause) != len(s.PauseEnd) || len(s.PauseQuantiles) != 5 {
		t.Fatal("history shape")
	}
	for i := 1; i < len(s.PauseQuantiles); i++ {
		if s.PauseQuantiles[i] < s.PauseQuantiles[i-1] {
			t.Fatal("unordered quantiles")
		}
	}
	debug.ReadGCStats(&s)
	if len(s.Pause) != len(s.PauseEnd) {
		t.Fatal("reuse shape")
	}
}
func TestFreeOSMemory(t *testing.T) {
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	debug.FreeOSMemory()
	runtime.ReadMemStats(&b)
	if b.NumForcedGC <= a.NumForcedGC {
		t.Fatal("no forced collection")
	}
}
