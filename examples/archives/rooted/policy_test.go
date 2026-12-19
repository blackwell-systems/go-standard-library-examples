package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestHostNames(t *testing.T) {
	for _, name := range []string{"con", "prn", "aux", "nul", "d/com1", "lpt9", "a/../b", "a//b", "a/.", "/abs", "a\\b", "Upper", "café", ".", ""} {
		if _, err := hostName(name); !errors.Is(err, errName) {
			t.Errorf("%q: %v", name, err)
		}
	}
	for _, name := range []string{"dir/oak", "com0", "com10", "lpt0", "a-1_b"} {
		got, err := hostName(name)
		if err != nil || got != filepath.FromSlash(name) {
			t.Errorf("%q: %q, %v", name, got, err)
		}
	}
}

func TestPlan(t *testing.T) {
	tree := map[string]node{"dir/oak": {body: []byte("oak")}, "dir": {directory: true}, "z": {}}
	entries, err := plan(tree)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, entry := range entries {
		got = append(got, entry.host)
	}
	want := []string{"dir", filepath.Join("dir", "oak"), "z"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order: %v", got)
	}
	for _, bad := range []map[string]node{
		{"dir/oak": {}}, {"dir": {}, "dir/oak": {}}, {"dir": {directory: true, body: []byte("x")}}, {"dir": {directory: true}, "dir/con": {}},
	} {
		if entries, err := plan(bad); err == nil || entries != nil {
			t.Fatalf("admitted invalid tree: %v, %v", entries, err)
		}
	}
}

type failedSink struct {
	writeErr, closeErr error
	closed             bool
}

func (s *failedSink) Write(p []byte) (int, error) { return 0, s.writeErr }
func (s *failedSink) Close() error                { s.closed = true; return s.closeErr }

func TestOwnedErrors(t *testing.T) {
	closeErr := errors.New("close failed")
	sink := &failedSink{writeErr: io.ErrClosedPipe, closeErr: closeErr}
	err := writeOwned(sink, []byte("oak"))
	if !sink.closed || !errors.Is(err, io.ErrClosedPipe) || !errors.Is(err, closeErr) {
		t.Fatalf("closed=%v error=%v", sink.closed, err)
	}
}

func TestPrivateStage(t *testing.T) {
	parent := t.TempDir()
	failure := errors.New("fill failed")
	got, err := withStage(parent, func(dir string) error {
		if err := os.WriteFile(filepath.Join(dir, "oak"), []byte("oak"), 0600); err != nil {
			return err
		}
		return failure
	})
	if got != "" || !errors.Is(err, failure) {
		t.Fatalf("%q %v", got, err)
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 0 {
		t.Fatalf("cleanup: %v %v", entries, err)
	}
	got, err = withStage(parent, func(dir string) error { return os.WriteFile(filepath.Join(dir, "oak"), []byte("oak"), 0600) })
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(got, "oak"))
	if err != nil || string(body) != "oak" {
		t.Fatalf("handoff: %q %v", body, err)
	}
	if err := os.RemoveAll(got); err != nil {
		t.Fatal(err)
	}
}
