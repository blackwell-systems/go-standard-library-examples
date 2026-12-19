//go:build go1.26

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGolden(t *testing.T) {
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

// The mode is fixed at startup, so each one needs its own process.
func TestModes(t *testing.T) {
	prog := filepath.Join(t.TempDir(), "fipsmode")
	if out, err := exec.Command("go", "build", "-o", prog, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for mode, file := range map[string]string{
		"off": "stdout.txt", "on": "stdout-on.txt", "only": "stdout-only.txt",
	} {
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(prog)
		cmd.Env = append(os.Environ(), "GODEBUG=fips140="+mode)
		got, err := cmd.Output()
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: %v\ngot %q, want %q", mode, err, got, want)
		}
	}
}
