package main

import (
	"errors"
	"fmt"
	"sync"
)

// tag::do[]
type settings struct {
	once  sync.Once
	value string
}

func (s *settings) get() string {
	s.once.Do(func() {
		s.value = "ready"
	})
	return s.value
}

// end::do[]

// tag::adapters[]
func adapters() {
	initialize := sync.OnceFunc(func() {
		fmt.Println("initialize")
	})
	initialize()
	initialize()

	name := sync.OnceValue(func() string {
		return "worker"
	})
	fmt.Println("name:", name(), name())

	attempts := 0
	load := sync.OnceValues(func() (int, error) {
		attempts++
		return 0, errors.New("configuration unavailable")
	})
	_, first := load()
	_, second := load()
	fmt.Println("cached failure:", first == second, attempts)
}

// end::adapters[]

func main() {
	var s settings
	fmt.Println("settings:", s.get(), s.get())
	adapters()
}
