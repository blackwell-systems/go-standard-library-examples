package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::select[]
func sum(inputs []<-chan int) int64 {
	cases := make([]reflect.SelectCase, len(inputs))
	for i, c := range inputs {
		cases[i] = reflect.SelectCase{
			Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c),
		}
	}
	var total int64
	for open := len(cases); open > 0; {
		i, v, ok := reflect.Select(cases)
		if !ok {
			cases[i].Chan = reflect.Value{} // disable the case
			open--
			continue
		}
		total += v.Int()
	}
	return total
}

// end::select[]

func run(w io.Writer) error {
	// tag::try[]
	c := reflect.MakeChan(reflect.TypeFor[chan int](), 1)
	try := func(state string) {
		v, ok := c.TryRecv()
		fmt.Fprintf(w, "%s: valid=%t ok=%t\n", state, v.IsValid(), ok)
	}
	try("empty")
	c.Send(reflect.ValueOf(0))
	try("holding a zero")
	c.Close()
	try("closed")
	// end::try[]

	// tag::use[]
	var inputs []<-chan int
	for _, n := range []int{3, 5, 7} {
		c := make(chan int)
		go func() {
			defer close(c)
			c <- n
			c <- n * 10
		}()
		inputs = append(inputs, c)
	}
	fmt.Fprintln(w, "sum:", sum(inputs))
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
