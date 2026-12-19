package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompilerBoundaries(t *testing.T) {
	cases := []struct {
		name string
		src  string
		ok   bool
	}{
		{"ordinary-interface-method", `type I interface{ M(int) int }`, true},
		{"generic-interface-method", `type I interface{ M[T any](T) T }`, false},
		{"concrete-method", `type X struct{}
func (X) M[T any](v T) T { return v }
var _ = X{}.M(1)`, true},
		{"generic-method-interface", `type X struct{}
func (X) M[T any](v T) T { return v }
var _ interface{ M(int) int } = X{}`, false},
		{"explicit-function", `func F[T any](v T) T { return v }
var _ = F[int]`, true},
		{"bare-function", `func F[T any](v T) T { return v }
var _ = F`, false},
		{"explicit-result", `func Zero[T any]() T { var z T; return z }
var n int = Zero[int]()`, true},
		{"result-context-only", `func Zero[T any]() T { var z T; return z }
var n int = Zero()`, false},
		{"literal-context", `func F[T any](v T) T { return v }
var _ = []func(int) int{F}`, true},
		{"overlapping-union", `type C interface{ int | ~int }`, false},
		{"disjoint-union", `type C interface{ ~int | ~string }`, true},
		{"uninstantiated-type", `type Box[T any] struct{ V T }
var b Box`, false},
		{"instantiated-type", `type Box[T any] struct{ V T }
var b Box[int]`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, "probe.go")
			if err := os.WriteFile(src,
				[]byte("package probe\n"+tc.src+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("go", "tool", "compile", "-lang=go1.27",
				"-o", filepath.Join(dir, "probe.o"), src)
			out, err := cmd.CombinedOutput()
			if tc.ok {
				if err != nil {
					t.Fatalf("valid probe rejected: %v\n%s", err, out)
				}
				return
			}
			exit, rejected := err.(*exec.ExitError)
			if !rejected || exit.ExitCode() <= 0 {
				t.Fatalf("expected compile rejection: %v\n%s", err, out)
			}
			// Compiler diagnostic status is not a stable exit-code contract.
			// Require the intended rejection, not a tool startup failure.
			want := map[string]string{
				"generic-interface-method": "interface method must have no type parameters",
				"generic-method-interface": "does not implement",
				"bare-function":            "without instantiation",
				"result-context-only":      "cannot infer T",
				"overlapping-union":        "overlapping terms",
				"uninstantiated-type":      "without instantiation",
			}[tc.name]
			if want == "" || !strings.Contains(string(out), want) {
				t.Fatalf("expected diagnostic %q: %s", want, out)
			}
		})
	}
}

// These are module-language probes using the current pinned toolchain,
// not tests of historical toolchain binaries.
func TestModuleLanguageBoundaries(t *testing.T) {
	inference := `func F[T any](v T) T { return v }
type Op func(int) int
var _ = []Op{F}
var _ = Op(F)
func send(ch chan Op) { ch <- F }`
	selfConstraint := `type Mergeable[T Mergeable[T]] interface{ Merge(T) T }
type P int
func (p P) Merge(q P) P { return p | q }
var _ Mergeable[P] = P(1)`
	cases := []struct {
		name, version, src, diagnostic string
	}{
		{"inference-go120", "1.20", inference, "go1.21"},
		{"inference-go121", "1.21", inference, ""},
		{"inference-go126", "1.26", inference, ""},
		{"inference-go127", "1.27", inference, ""},
		{"self-constraint-go125", "1.25", selfConstraint, ""},
		{"self-constraint-invalid", "1.25", selfConstraint + "\nvar _ Mergeable[int]", "missing method Merge"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "go.mod"),
				[]byte("module example.com/probe\n\ngo "+tc.version+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "probe.go"),
				[]byte("package probe\n"+tc.src+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("go", "build", ".")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off", "GOFLAGS=")
			out, err := cmd.CombinedOutput()
			if tc.diagnostic == "" {
				if err != nil {
					t.Fatalf("valid module rejected: %v\n%s", err, out)
				}
				return
			}
			exit, rejected := err.(*exec.ExitError)
			if !rejected || exit.ExitCode() <= 0 || !strings.Contains(string(out), tc.diagnostic) {
				t.Fatalf("expected rejection containing %q: %v\n%s", tc.diagnostic, err, out)
			}
		})
	}
}
