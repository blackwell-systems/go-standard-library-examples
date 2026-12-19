//go:build !failing

package reporting

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"testing"
	"time"
)

// TestFailureOutput runs the failing test of count_test.go through the go
// command and compares the test log, without timings, with output.txt.
func TestFailureOutput(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test",
		"-tags=failing", "-count=1", "-run=^TestRecord$", ".")
	out, err := cmd.Output()
	var exit *exec.ExitError
	if ctx.Err() != nil || !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("go test: %v\n%s", err, out)
	}
	out = regexp.MustCompile(` \(\d+\.\d+s\)|\nFAIL\t(?s:.*)`).
		ReplaceAll(out, nil)
	out = append(out, '\n')
	want, err := os.ReadFile("output.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(want) {
		t.Fatalf("got\n%s\nwant\n%s", out, want)
	}
}
