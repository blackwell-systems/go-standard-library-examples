package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const compatibilitySource = `package main
import ("fmt"; "time")
func main() {
	t := time.NewTimer(time.Hour)
	defer t.Stop()
	fmt.Println(cap(t.C))
}
`

func isolatedCommand(t *testing.T, dir, name, debug string,
	args ...string) ([]byte, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=local", "GOWORK=off",
		"GOFLAGS=", "GOENV=off", "GODEBUG="+debug, "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("subprocess timeout: %v", ctx.Err())
	}
	return out, err
}

func writeProbe(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestOldModuleTimerChannel(t *testing.T) {
	dir := t.TempDir()
	writeProbe(t, dir, "go.mod", "module example.test/legacy\n\ngo 1.22\n")
	writeProbe(t, dir, "main.go", compatibilitySource)
	bin := filepath.Join(dir, "probe.exe")
	if out, err := isolatedCommand(t, dir, "go", "", "build", "-o", bin, "."); err != nil {
		t.Fatalf("legacy module: %v\n%s", err, out)
	}
	for _, value := range []string{"", "asynctimerchan=0", "asynctimerchan=1", "asynctimerchan=2"} {
		t.Run(value, func(t *testing.T) {
			out, err := isolatedCommand(t, dir, bin, value)
			if value == "" || value == "asynctimerchan=0" {
				if err != nil || string(out) != "0\n" {
					t.Fatalf("synchronous capacity: %v\n%s", err, out)
				}
				return
			}
			if _, ok := err.(*exec.ExitError); !ok ||
				!strings.Contains(string(out), "asynctimerchan") {
				t.Fatalf("expected removed setting rejection: %v\n%s", err, out)
			}
		})
	}
}

func TestRemovedDebugDirective(t *testing.T) {
	dir := t.TempDir()
	writeProbe(t, dir, "go.mod", "module example.test/debug\n\ngo 1.27\n")
	for _, value := range []string{"0", "1", "2"} {
		t.Run(value, func(t *testing.T) {
			source := "//go:debug asynctimerchan=" + value + "\n\n" + compatibilitySource
			writeProbe(t, dir, "main.go", source)
			out, err := isolatedCommand(t, dir, "go", "", "build", "-o",
				filepath.Join(dir, "probe.exe"), ".")
			if value == "0" {
				if err != nil {
					t.Fatalf("final default: %v\n%s", err, out)
				}
				return
			}
			if _, ok := err.(*exec.ExitError); !ok ||
				!strings.Contains(string(out), "asynctimerchan") {
				t.Fatalf("expected removed directive rejection: %v\n%s", err, out)
			}
		})
	}
}

func TestTZDataBuildMechanisms(t *testing.T) {
	dir := t.TempDir()
	writeProbe(t, dir, "go.mod", "module example.test/zones\n\ngo 1.27\n")
	const source = "package main\nimport \"time\"\nfunc main() { _ = time.UTC }\n"
	for _, tc := range []struct {
		name   string
		source string
		tags   []string
		want   bool
	}{
		{"default", source, nil, false},
		{"blank-import", "package main\nimport (\"time\"; _ \"time/tzdata\")\nfunc main() { _ = time.UTC }\n", nil, true},
		{"build-tag", source, []string{"-tags=timetzdata"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeProbe(t, dir, "main.go", tc.source)
			args := append([]string{"list", "-deps"}, tc.tags...)
			out, err := isolatedCommand(t, dir, "go", "", append(args, ".")...)
			if err != nil {
				t.Fatalf("dependency list: %v\n%s", err, out)
			}
			found := false
			for _, line := range strings.Fields(string(out)) {
				found = found || line == "time/tzdata"
			}
			if found != tc.want {
				t.Fatal("embedded data dependency", found, tc.want)
			}
			args = append([]string{"build", "-o", filepath.Join(dir, "probe.exe")}, tc.tags...)
			if out, err := isolatedCommand(t, dir, "go", "", append(args, ".")...); err != nil {
				t.Fatalf("deployment build: %v\n%s", err, out)
			}
		})
	}
}
