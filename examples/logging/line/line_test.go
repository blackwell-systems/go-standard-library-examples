package line

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

type sink struct {
	bytes.Buffer
	writes int
}

func (s *sink) Write(p []byte) (int, error) {
	s.writes++
	return s.Buffer.Write(p)
}

func TestLineFormatting(t *testing.T) {
	var s sink
	// tag::line-output[]
	l := log.New(&s, "record: ", 0)
	l.Print("oak")
	l.Printf("count=%d\n", 2)
	l.Println("elm", 3)
	// end::line-output[]
	want := "record: oak\nrecord: count=2\nrecord: elm 3\n"
	if s.String() != want || s.writes != 3 {
		t.Fatalf("got %q in %d writes", s.String(), s.writes)
	}
	if l.Writer() != &s || l.Prefix() != "record: " || l.Flags() != 0 {
		t.Fatal("unexpected logger configuration")
	}
	l.SetPrefix("next: ")
	l.SetFlags(log.Lmsgprefix)
	l.Print("done")
	if !strings.HasSuffix(s.String(), "next: done\n") {
		t.Fatal(s.String())
	}
}

func TestOneLoggerSerializesWrites(t *testing.T) {
	var s sink // intentionally no lock: only the logger accesses it
	l := log.New(&s, "", 0)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			l.Printf("item=%02d", i)
		}(i)
	}
	wg.Wait()
	got := strings.Split(strings.TrimSuffix(s.String(), "\n"), "\n")
	seen := make(map[string]int)
	for _, line := range got {
		seen[line]++
	}
	if s.writes != 16 || len(got) != 16 || len(seen) != 16 {
		t.Fatalf("writes=%d lines=%v", s.writes, got)
	}
	for i := 0; i < 16; i++ {
		if seen[fmt.Sprintf("item=%02d", i)] != 1 {
			t.Fatalf("missing item %d", i)
		}
	}
}

var errSink = errors.New("synthetic sink failure")

type partialSink struct {
	prefix []byte
	calls  int
}

func (s *partialSink) Write(p []byte) (int, error) {
	s.calls++
	n := min(2, len(p))
	s.prefix = append(s.prefix, p[:n]...)
	return n, errSink
}

func TestOutputErrorAndPartialWrite(t *testing.T) {
	var s partialSink
	// tag::output-error[]
	l := log.New(&s, "", 0)
	err := l.Output(1, "oak")
	if !errors.Is(err, errSink) {
		t.Fatalf("Output error: %v", err)
	}
	l.Print("elm") // no error result
	// end::output-error[]
	if string(s.prefix) != "oael" || s.calls != 2 {
		t.Fatalf("prefix=%q calls=%d", s.prefix, s.calls)
	}
}

func TestPanicLogsThenPanics(t *testing.T) {
	var s bytes.Buffer
	l := log.New(&s, "", 0)
	var got any
	func() {
		defer func() { got = recover() }()
		l.Panic("broken")
	}()
	if got != "broken" || s.String() != "broken\n" {
		t.Fatalf("panic=%v output=%q", got, s.String())
	}
}

func TestFatalExitsWithoutDeferredCleanup(t *testing.T) {
	if os.Getenv("BOOK_LOG_FATAL_CHILD") == "1" {
		defer fmt.Fprintln(os.Stdout, "deferred-marker")
		l := log.New(os.Stdout, "", 0)
		l.Fatal("fatal-marker")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFatalExitsWithoutDeferredCleanup$")
	cmd.Env = append(os.Environ(), "BOOK_LOG_FATAL_CHILD=1")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if ctx.Err() != nil || !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("exit=%v ctx=%v output=%q", err, ctx.Err(), out)
	}
	if !bytes.Contains(out, []byte("fatal-marker\n")) || bytes.Contains(out, []byte("deferred-marker")) {
		t.Fatalf("unexpected output %q", out)
	}
}

var _ io.Writer = (*partialSink)(nil)
