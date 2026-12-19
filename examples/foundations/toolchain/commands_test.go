package toolchain

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestTargetFiles(t *testing.T) {
	for _, tc := range []struct {
		os, file string
	}{
		{"linux", "target_linux.go"},
		{"windows", "target_windows.go"},
		{"darwin", "target_other.go"},
	} {
		t.Run(tc.os, func(t *testing.T) {
			cmd := exec.Command("go", "list", "-f",
				"{{join .GoFiles \" \"}}", "./report/reading/testdata/target")
			cmd.Env = append(cmd.Environ(), "GOOS="+tc.os,
				"GOARCH=amd64", "CGO_ENABLED=0", "GOFLAGS=",
				"GOENV=off", "GOTOOLCHAIN=local", "GOWORK=off")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("go list: %v\n%s", err, out)
			}
			if got, want := strings.TrimSpace(string(out)), "main.go "+tc.file; got != want {
				t.Fatalf("selected %q; want %q", got, want)
			}
		})
	}
}

func TestDiagnosisOutput(t *testing.T) {
	want, err := os.ReadFile("report/reading/go-list.txt")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "list", "-f",
		"{{.Name}} {{.GoFiles}} {{.TestGoFiles}}", "./report/reading")
	cmd.Env = append(cmd.Environ(), "GOFLAGS=", "GOENV=off",
		"GOTOOLCHAIN=local", "GOWORK=off")
	got, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, got)
	}
	if string(got) != string(want) {
		t.Fatalf("go list = %q; want %q", got, want)
	}
}
