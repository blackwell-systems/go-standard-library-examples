package main

import "fmt"

// tag::slot[]
type Slot[T any] struct {
	value T
	set   bool
}

func (s *Slot[T]) Put(v T) {
	s.value, s.set = v, true
}

func (s Slot[T]) Get() (T, bool) {
	return s.value, s.set
}

// end::slot[]

// tag::reader[]
type Source[T any] interface {
	Get() (T, bool)
}

func ReadOr[T any](s Source[T], fallback T) T {
	if v, ok := s.Get(); ok {
		return v
	}
	return fallback
}

var _ Source[int] = Slot[int]{}

// end::reader[]

func main() {
	// tag::example[]
	var count Slot[int]
	fmt.Println(ReadOr(count, -1))
	count.Put(0)
	fmt.Println(ReadOr(count, -1))
	var name Slot[string]
	name.Put("ready")
	fmt.Println(ReadOr(name, "missing"))
	// end::example[]
}
