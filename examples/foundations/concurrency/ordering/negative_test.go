package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestNegativeProbes(t *testing.T) {
	if os.Getenv("CONCURRENCY_NEGATIVE_PROBES") != "1" {
		t.Skip("explicitly enable isolated failing programs")
	}
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"race", []string{"run", "-race", "./testdata/race"},
			[]string{"WARNING: DATA RACE"}},
		{"deadlock", []string{"run", "./testdata/deadlock"},
			[]string{"all goroutines are asleep - deadlock"}},
		{"direction", []string{"build", "./testdata/direction"},
			[]string{"receive-only channel", "send-only channel"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, "go", tc.args...)
			cmd.Env = append(cmd.Environ(), "GORACE=halt_on_error=1")
			out, err := cmd.CombinedOutput()
			if ctx.Err() != nil {
				t.Fatalf("probe did not complete: %v", ctx.Err())
			}
			exit, rejected := err.(*exec.ExitError)
			if !rejected || exit.ExitCode() <= 0 {
				t.Fatalf("expected failure: %v\n%s", err, out)
			}
			for _, want := range tc.want {
				if !strings.Contains(string(out), want) {
					t.Fatalf("missing diagnostic %q:\n%s", want, out)
				}
			}
		})
	}
}
