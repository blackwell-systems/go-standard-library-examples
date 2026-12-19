package main

import "fmt"

// tag::types[]
type Namer interface{ Name() string }

type Record struct{ Label string }

func (r *Record) Name() string {
	if r == nil {
		return "absent"
	}
	return r.Label
}

// end::types[]

// tag::example[]
func main() {
	var n Namer
	fmt.Println("nil interface:", n == nil)
	var p *Record
	n = p
	fmt.Println("typed nil:", n == nil, p == nil)
	fmt.Println("nil receiver:", n.Name())
	p = &Record{Label: "ready"}
	n = p
	p.Label = "done"
	fmt.Println("shared:", n.Name())
	var a, b any = 7, int64(7)
	fmt.Println("different types:", a == b)
	var s any = []int{1}
	fmt.Println("slice versus nil:", s == nil)
}

// end::example[]
