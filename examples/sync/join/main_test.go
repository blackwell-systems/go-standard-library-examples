package main

import (
	"errors"
	"strconv"
	"sync"
	"testing"
)

func TestJoining(t *testing.T) {
	for _, parse := range []func([]string) []result{parseAll, parseExplicit} {
		for range 100 {
			out := parse([]string{"12", "bad", "7"})
			if len(out) != 3 || out[0].value != 12 || out[0].err != nil ||
				!errors.Is(out[1].err, strconv.ErrSyntax) ||
				out[2].value != 7 || out[2].err != nil {
				t.Fatalf("results: %v", out)
			}
		}
		if len(parse(nil)) != 0 {
			t.Fatal("empty input produced results")
		}
	}
}

func TestNestedAndReuse(t *testing.T) {
	var wg sync.WaitGroup
	var value int
	wg.Go(func() {
		wg.Go(func() { value = 1 })
	})
	wg.Wait()
	if value != 1 {
		t.Fatal("nested task not joined")
	}
	wg.Go(func() { value = 2 })
	wg.Wait()
	if value != 2 {
		t.Fatal("reused group did not join")
	}
}
