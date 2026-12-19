package main

import (
	"bytes"
	"errors"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestLocalReplay(t *testing.T) {
	for _, seed := range []int64{0, 1, -7, 7, 1<<62 + 1} {
		a := rand.New(rand.NewSource(seed))
		b := rand.New(rand.NewSource(seed))
		for _, bound := range []int{1, 2, 3, 10, 100003} {
			for i := 0; i < 128; i++ {
				x, y := a.Intn(bound), b.Intn(bound)
				if x != y || x < 0 || x >= bound {
					t.Fatal(seed, bound, x, y)
				}
			}
		}
	}
}

func TestLegacySeedCompatibility(t *testing.T) {
	// The explicit compatibility switch is isolated in a subprocess.
	if os.Getenv("BOOK_SEED_CHILD") == "1" {
		rand.Seed(7)
		a := rand.New(rand.NewSource(7))
		for i := 0; i < 32; i++ {
			if x, y := rand.Intn(10), a.Intn(10); x != y {
				t.Fatal(x, y)
			}
		}
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestLegacySeedCompatibility$")
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GODEBUG=") &&
			!strings.HasPrefix(entry, "BOOK_SEED_CHILD=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GODEBUG=randseednop=0", "BOOK_SEED_CHILD=1")
	if data, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, data)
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
		t.Fatalf("got %q want %q", b.Bytes(), want)
	}
}

type failingWriter struct {
	calls, failAt int
	err           error
}

func (w *failingWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == w.failAt {
		return 0, w.err
	}
	return len(p), nil
}

func TestWriteErrors(t *testing.T) {
	sentinel := errors.New("injected failure")
	for k := 1; k <= 3; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, err, w.calls)
		}
	}
}
