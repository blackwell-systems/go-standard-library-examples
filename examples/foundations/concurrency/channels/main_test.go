package main

import (
	"slices"
	"testing"
)

func TestDrain(t *testing.T) {
	ch := make(chan int)
	go produce(ch)
	if got := drain(ch); !slices.Equal(got, []int{0, 8}) {
		t.Fatal(got)
	}
}

func TestBuffered(t *testing.T) {
	a, okA, b, okB := buffered()
	if a != 0 || !okA || b != 0 || okB {
		t.Fatal(a, okA, b, okB)
	}
}

func TestFullAndNil(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 1
	select {
	case ch <- 2:
		t.Fatal("send into full buffer succeeded")
	default:
	}
	var absent chan int
	select {
	case <-absent:
		t.Fatal("nil receive became ready")
	case absent <- 2:
		t.Fatal("nil send became ready")
	default:
	}
}

func TestCloseAndSendPanic(t *testing.T) {
	ch := make(chan int)
	close(ch)
	for _, fn := range []func(){
		func() { close(ch) },
		func() { ch <- 1 },
		func() { close((chan int)(nil)) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			fn()
		}()
	}
}
