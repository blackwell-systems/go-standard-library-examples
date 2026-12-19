package collection

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"runtime"
	"runtime/pprof"
	"testing"
)

func envelope(t *testing.T, b *bytes.Buffer) {
	t.Helper()
	r, err := gzip.NewReader(b)
	if err != nil {
		t.Fatal(err)
	}
	n, err := io.Copy(io.Discard, r)
	if closeErr := r.Close(); err != nil || closeErr != nil || n == 0 {
		t.Fatalf("envelope %d bytes, read %v, close %v", n, err, closeErr)
	}
}

// tag::cpu-collection[]
func TestCPUCollection(t *testing.T) {
	var staged bytes.Buffer
	if err := pprof.StartCPUProfile(&staged); err != nil {
		t.Fatal(err)
	}
	func() {
		defer pprof.StopCPUProfile()
		var second bytes.Buffer
		if err := pprof.StartCPUProfile(&second); err == nil {
			t.Error("second collection accepted")
		}
		var sum uint64
		for i := range 100000 {
			sum += uint64(i) * uint64(i)
		}
		runtime.KeepAlive(sum)
	}()
	envelope(t, &staged)
}

// end::cpu-collection[]

var errSink = errors.New("profile output refused")

type refusedWriter struct{ err error }

func (w *refusedWriter) Write([]byte) (int, error) {
	w.err = errSink
	return 0, w.err
}

func TestHeapCollection(t *testing.T) {
	var staged bytes.Buffer
	if err := pprof.WriteHeapProfile(&staged); err != nil {
		t.Fatal(err)
	}
	envelope(t, &staged)
	sink := new(refusedWriter)
	err := pprof.WriteHeapProfile(sink)
	if !errors.Is(sink.err, errSink) {
		t.Fatal("writer refusal not observed")
	}
	t.Logf("heap profile return: %v; writer: %v", err, sink.err)
}
