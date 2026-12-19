package flight

import (
	"bytes"
	"context"
	"errors"
	"runtime/trace"
	"testing"
	"time"
)

var refusal = errors.New("snapshot refused")

type refusedWriter struct{}

func (refusedWriter) Write([]byte) (int, error) {
	return 0, refusal
}

// tag::recorder-lifecycle[]
func TestRecorderLifecycle(t *testing.T) {
	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{
		MinAge:   time.Second,
		MaxBytes: 1 << 20,
	})
	if err := fr.Start(); err != nil {
		t.Fatal(err)
	}
	defer fr.Stop()
	if !fr.Enabled() || fr.Start() == nil {
		t.Fatal("unexpected recorder state")
	}
	trace.Log(context.Background(), "book", "snapshot")
	var b bytes.Buffer
	n, err := fr.WriteTo(&b)
	if err != nil || n <= 0 || n != int64(b.Len()) {
		t.Fatalf("snapshot %d bytes, error %v", n, err)
	}
	fr.Stop()
	if fr.Enabled() {
		t.Fatal("recorder still active")
	}
	if _, err := fr.WriteTo(&b); err == nil {
		t.Fatal("inactive snapshot accepted")
	}
}

// end::recorder-lifecycle[]

func TestRecorderRefusal(t *testing.T) {
	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{})
	if err := fr.Start(); err != nil {
		t.Fatal(err)
	}
	defer fr.Stop()
	n, err := fr.WriteTo(refusedWriter{})
	if n != 0 || !errors.Is(err, refusal) {
		t.Fatalf("snapshot %d, error %v", n, err)
	}
	var b bytes.Buffer
	if n, err := fr.WriteTo(&b); err != nil || n <= 0 {
		t.Fatalf("second snapshot %d, error %v", n, err)
	}
}

func TestRecorderCoexistence(t *testing.T) {
	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{})
	if err := fr.Start(); err != nil {
		t.Fatal(err)
	}
	defer fr.Stop()
	second := trace.NewFlightRecorder(trace.FlightRecorderConfig{})
	if err := second.Start(); err == nil {
		second.Stop()
		t.Fatal("second flight recorder accepted")
	}
	var direct bytes.Buffer
	if err := trace.Start(&direct); err != nil {
		t.Fatal(err)
	}
	func() {
		defer trace.Stop()
		trace.Log(context.Background(), "book", "coexist")
	}()
	if !fr.Enabled() || direct.Len() == 0 {
		t.Fatal("direct collection or recorder state")
	}
	var b bytes.Buffer
	if n, err := fr.WriteTo(&b); err != nil || n <= 0 {
		t.Fatalf("snapshot %d, error %v", n, err)
	}
}
