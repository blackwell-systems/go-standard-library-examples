package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"structs"
	"testing"
	"time"
	"unsafe"
)

type marker structs.HostLayout

type derived struct {
	_ marker
	A byte
	B uint64
}

func layout() (size, align, offset uintptr) {
	var p point
	return unsafe.Sizeof(p), unsafe.Alignof(p), unsafe.Offsetof(p.B)
}

func TestOrdinaryLayout(t *testing.T) {
	var d derived
	size, align, offset := layout()
	if size < offset+8 || offset < 1 || size%align != 0 {
		t.Fatal(size, align, offset)
	}
	if size != unsafe.Sizeof(d) || align != unsafe.Alignof(d) ||
		offset != unsafe.Offsetof(d.B) {
		t.Fatal("pinned ordinary layout comparison")
	}
	t.Logf("%s/%s size=%d align=%d offset=%d",
		runtime.GOOS, runtime.GOARCH, size, align, offset)
	var o outer
	if unsafe.Offsetof(o.P) != 0 ||
		unsafe.Sizeof(o.P) != unsafe.Sizeof(payload{}) {
		t.Fatal("nested payload retains its own type")
	}
	var unmarked unmarkedOuter
	if unsafe.Offsetof(unmarked.P) < 1 ||
		unsafe.Sizeof(unmarked.P) != unsafe.Sizeof(point{}) {
		t.Fatal("marked field retains its own type")
	}
}

func TestMarkerBuilds(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  []string
		want string
	}{
		{"plain-conversion", nil, "cannot convert"},
		{"wasm-exact", []string{"GOOS=wasip1", "GOARCH=wasm"}, ""},
		{"wasm-derived", []string{"GOOS=wasip1", "GOARCH=wasm"},
			"go:wasmimport: unsupported parameter type"},
		{"wasm-nested", []string{"GOOS=wasip1", "GOARCH=wasm"},
			"go:wasmimport: unsupported parameter type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			target := filepath.Join(t.TempDir(), "probe")
			cmd := exec.CommandContext(ctx, "go", "build", "-o", target,
				"./testdata/"+tc.name)
			cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=local", "CGO_ENABLED=0")
			cmd.Env = append(cmd.Env, tc.env...)
			out, err := cmd.CombinedOutput()
			if ctx.Err() != nil {
				t.Fatalf("probe timeout: %v", ctx.Err())
			}
			if tc.want == "" {
				if err != nil {
					t.Fatalf("positive build: %v\n%s", err, out)
				}
				return
			}
			if _, ok := err.(*exec.ExitError); !ok ||
				!strings.Contains(string(out), tc.want) {
				t.Fatalf("expected %q: %v\n%s", tc.want, err, out)
			}
		})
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
