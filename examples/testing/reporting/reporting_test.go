package reporting

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

func fatal(t *testing.T) { t.Helper(); t.Fatal("marker-fatal") }

// tag::failure-child[]
func TestFailureChild(t *testing.T) {
	if os.Getenv("BOOK_FAILURE_CHILD") != "1" {
		t.Skip("subprocess only")
	}
	t.Cleanup(func() { fmt.Println("marker-cleanup") })
	defer fmt.Println("marker-defer")
	t.Error("marker-error")
	fmt.Println("marker-continued")
	fatal(t)
	fmt.Println("marker-unreachable")
}

// end::failure-child[]

// tag::failure-observation[]
func TestFailureObservation(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0],
		"-test.run=^TestFailureChild$", "-test.v")
	cmd.Env = append(os.Environ(), "BOOK_FAILURE_CHILD=1")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if ctx.Err() != nil || !errors.As(err, &exit) ||
		exit.ExitCode() != 1 {
		t.Fatalf("child: %v, %s", err, out)
	}
	markers := []string{"marker-error", "marker-continued",
		"marker-fatal", "marker-defer", "marker-cleanup"}
	last := -1
	for _, marker := range markers {
		next := bytes.Index(out, []byte(marker))
		if next <= last {
			t.Fatalf("missing or unordered %s: %s", marker, out)
		}
		last = next
	}
	if bytes.Contains(out, []byte("marker-unreachable")) {
		t.Fatal("execution continued after Fatal")
	}
}

// end::failure-observation[]
