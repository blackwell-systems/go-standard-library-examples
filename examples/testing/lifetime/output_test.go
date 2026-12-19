package lifetime

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"testing"
	"time"
)

// TestVerboseOutput compares the verbose output of TestParent, without
// timings, with output.txt.
func TestVerboseOutput(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, os.Args[0],
		"-test.run=^TestParent$", "-test.v", "-test.count=1").Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out = regexp.MustCompile(` \(\d+\.\d+s\)`).ReplaceAll(out, nil)
	want, err := os.ReadFile("output.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(want) {
		t.Fatalf("got\n%s\nwant\n%s", out, want)
	}
}
