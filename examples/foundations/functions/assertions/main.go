package main

import "fmt"

// tag::types[]
type Namer interface{ Name() string }
type Resettable interface{ Reset() }

type Record struct{ Label string }

func (r *Record) Name() string { return r.Label }
func (r *Record) Reset()       { r.Label = "" }

func classify(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil interface"
	case *Record:
		if v == nil {
			return "nil record"
		}
		return "record: " + v.Name()
	case Namer:
		return "name: " + v.Name()
	case int, string:
		return "scalar"
	default:
		return "other"
	}
}

// end::types[]

// tag::example[]
func main() {
	var n Namer = &Record{Label: "ready"}
	p, ok := n.(*Record)
	fmt.Println("concrete:", p.Label, ok)
	r, ok := n.(Resettable)
	fmt.Println("optional:", ok)
	if ok {
		r.Reset()
	}
	fmt.Printf("after reset: %q\n", n.Name())
	var x any = "ready"
	v, ok := x.(int)
	fmt.Println("failed:", v, ok)
	fmt.Println(classify(nil))
	fmt.Println(classify((*Record)(nil)))
	fmt.Println(classify(&Record{Label: "done"}))
	fmt.Println(classify(7))
}

// end::example[]
