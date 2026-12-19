package main

import "fmt"

// tag::types[]
type Namer interface{ Name() string }

type Label string

func (l Label) Name() string { return string(l) }

type Record struct{ ID int }

func (r Record) Name() string { return fmt.Sprint(r.ID) }

type NameFunc func() string

func (f NameFunc) Name() string { return f() }

func display(n Namer) string { return "name: " + n.Name() }

// end::types[]

// tag::example[]
func main() {
	fmt.Println(display(Label("ready")))
	fmt.Println(display(Record{ID: 7}))
	fmt.Println(display(NameFunc(func() string { return "callback" })))
}

// end::example[]
