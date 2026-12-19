package main

import (
	"io"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

func TestPolicyRestored(t *testing.T) {
	limit := debug.SetMemoryLimit(-1)
	percent := debug.SetGCPercent(100)
	defer debug.SetGCPercent(percent)
	policy(io.Discard)
	if got := debug.SetMemoryLimit(-1); got != limit {
		t.Fatalf("limit %d, want %d", got, limit)
	}
	if got := debug.SetGCPercent(100); got != 100 {
		t.Fatalf("percent %d, want 100", got)
	}
}

func TestHistory(t *testing.T) {
	runtime.GC()
	s := debug.GCStats{PauseQuantiles: make([]time.Duration, 5)}
	debug.ReadGCStats(&s)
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
