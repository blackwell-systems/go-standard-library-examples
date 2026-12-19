package main

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type recorder struct {
	calls                       []string
	writeErr, syncErr, closeErr error
}

func (r *recorder) Write(p []byte) (int, error) {
	r.calls = append(r.calls, "flush")
	if r.writeErr != nil {
		return 0, r.writeErr
	}
	return len(p), nil
}

func (r *recorder) Sync() error {
	r.calls = append(r.calls, "sync")
	return r.syncErr
}

func (r *recorder) Close() error {
	r.calls = append(r.calls, "close")
	return r.closeErr
}

func TestFinish(t *testing.T) {
	broken := errors.New("write")
	syncFailure := errors.New("sync")
	closeFailure := errors.New("close")
	for _, tc := range []struct {
		name string
		r    recorder
		want []string
		errs []error
	}{
		{"success", recorder{}, []string{"flush", "sync", "close"}, nil},
		{"flush", recorder{writeErr: broken, closeErr: closeFailure},
			[]string{"flush", "close"}, []error{broken, closeFailure}},
		{"sync", recorder{syncErr: syncFailure, closeErr: closeFailure},
			[]string{"flush", "sync", "close"}, []error{syncFailure, closeFailure}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buffer := bufio.NewWriter(&tc.r)
			if _, err := buffer.WriteString("data"); err != nil {
				t.Fatal(err)
			}
			err := finish(buffer, &tc.r)
			if !slices.Equal(tc.r.calls, tc.want) || (err == nil) != (len(tc.errs) == 0) {
				t.Fatal(tc.r.calls, err)
			}
			for _, want := range tc.errs {
				if !errors.Is(err, want) {
					t.Fatal(err, want)
				}
			}
		})
	}
}

func TestPublishFailureCleanup(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "existing-directory")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := publishSibling(target, []byte("data"), 0o600); err == nil {
		t.Fatal("rename file over directory must fail")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "existing-directory" {
		t.Fatal(entries, err)
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
