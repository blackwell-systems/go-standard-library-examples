package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// tag::lost-update[]
func increment(split bool) int64 {
	var n atomic.Int64
	ready := make(chan struct{}, 2)
	proceed := make(chan struct{})
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if split {
				old := n.Load()
				ready <- struct{}{}
				<-proceed
				n.Store(old + 1)
			} else {
				n.Add(1)
			}
		}()
	}
	if split {
		<-ready
		<-ready
		close(proceed)
	}
	wg.Wait()
	return n.Load()
}

// end::lost-update[]

// tag::counter[]
func counter() {
	var n atomic.Int64
	n.Store(10)
	fmt.Println("load:", n.Load())
	fmt.Println("add (new):", n.Add(3))
	fmt.Println("swap (old):", n.Swap(20))
	fmt.Println("stale CAS:", n.CompareAndSwap(13, 21))
	fmt.Println("current CAS:", n.CompareAndSwap(20, 21))
	fmt.Println("final:", n.Load())
}

// end::counter[]

// tag::bits[]
func bits() {
	var flags atomic.Uint32
	const ready, draining = 1 << 0, 1 << 1
	fmt.Println("or (old):", flags.Or(ready|draining))
	fmt.Println("and (old):", flags.And(^uint32(ready)))
	fmt.Println("flags:", flags.Load())
}

// end::bits[]

// tag::flag[]
func flag() {
	var started atomic.Bool
	fmt.Println("first:", started.CompareAndSwap(false, true))
	fmt.Println("second:", started.CompareAndSwap(false, true))
	fmt.Println("swap (old):", started.Swap(false))
	started.Store(true)
	fmt.Println("flag:", started.Load())
}

// end::flag[]

// tag::primitive[]
func primitive() {
	var n int64
	atomic.StoreInt64(&n, 10)
	fmt.Println("raw load:", atomic.LoadInt64(&n))
	fmt.Println("raw add (new):", atomic.AddInt64(&n, 3))
	fmt.Println("raw swap (old):", atomic.SwapInt64(&n, 20))
	fmt.Println("raw CAS:", atomic.CompareAndSwapInt64(&n, 20, 21))
	fmt.Println("raw or (old):", atomic.OrInt64(&n, 2))
	fmt.Println("raw and (old):", atomic.AndInt64(&n, 7))
	fmt.Println("raw final:", atomic.LoadInt64(&n))
}

// end::primitive[]

func main() {
	fmt.Println("split increments:", increment(true))
	fmt.Println("atomic increments:", increment(false))
	counter()
	bits()
	flag()
	primitive()
}
