package main

import (
	"errors"
	"testing"
	"time"
)

func TestWait(t *testing.T) {
	in := make(chan int, 1)
	in <- 42
	if v, err := wait(in, nil); v != 42 || err != nil {
		t.Fatal(v, err)
	}
	close(in)
	if _, err := wait(in, nil); !errors.Is(err, errClosed) {
		t.Fatal(err)
	}
	expired := make(chan time.Time, 1)
	expired <- time.Time{}
	if _, err := wait(nil, expired); !errors.Is(err, errTimeout) {
		t.Fatal(err)
	}
}

func TestTimer(t *testing.T) {
	if _, err := within(nil, 0); !errors.Is(err, errTimeout) {
		t.Fatal(err)
	}
}

func TestBothReady(t *testing.T) {
	in := make(chan int, 1)
	in <- 42
	expired := make(chan time.Time, 1)
	expired <- time.Time{}
	v, err := wait(in, expired)
	if !(v == 42 && err == nil || errors.Is(err, errTimeout)) {
		t.Fatal(v, err)
	}
}
