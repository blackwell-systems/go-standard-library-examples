package profiles

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"runtime/pprof"
	"sync/atomic"
	"testing"
)

var serial atomic.Uint64

var profile = pprof.NewProfile("book.synthetic.resource")

// tag::profile-lifetime[]
func TestProfileLifetime(t *testing.T) {
	p := profile
	key := serial.Add(1)
	baseline := p.Count()
	p.Add(key, 0)
	t.Cleanup(func() { p.Remove(key) })
	if p.Count() != baseline+1 {
		t.Fatal("missing observation")
	}
	p.Remove(key)
	if p.Count() != baseline {
		t.Fatal("observation retained")
	}
}

// end::profile-lifetime[]

// tag::profile-artifact[]
func TestProfileArtifact(t *testing.T) {
	p := profile
	key := serial.Add(1)
	p.Add(key, 0)
	defer p.Remove(key)
	var b bytes.Buffer
	if err := p.WriteTo(&b, 0); err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(&b)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	closeErr := r.Close()
	if err != nil || closeErr != nil || len(data) == 0 {
		t.Fatalf("profile envelope: %v %v", err, closeErr)
	}
}

// end::profile-artifact[]

var errSink = errors.New("profile sink refused")

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errSink }

func TestProfileWriteFailure(t *testing.T) {
	p := profile
	key := serial.Add(1)
	p.Add(key, 0)
	defer p.Remove(key)
	if err := p.WriteTo(failWriter{}, 1); !errors.Is(err, errSink) {
		t.Fatalf("writer error %v", err)
	}
}
