package main

import (
	"errors"
	"strconv"
	"testing"
)

func TestCollect(t *testing.T) {
	for range 100 {
		got := collect([]string{"12", "bad", "7"})
		if len(got) != 3 || got[0].index != 0 || got[0].value != 12 ||
			got[0].err != nil || got[1].index != 1 ||
			!errors.Is(got[1].err, strconv.ErrSyntax) ||
			got[2].index != 2 || got[2].value != 7 || got[2].err != nil {
			t.Fatal(got)
		}
	}
	if len(collect(nil)) != 0 {
		t.Fatal("empty input produced a result")
	}
}
