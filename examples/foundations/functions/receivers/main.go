package main

import "fmt"

// tag::types[]
type Record struct {
	Count int
	Data  []byte
}

func (r Record) Mark() {
	r.Count++
	r.Data[0] = 'X'
}

func (r *Record) Add(n int) {
	r.Count += n
}

// end::types[]

// tag::example[]
func main() {
	r := Record{Count: 1, Data: []byte("AB")}
	r.Mark()
	fmt.Printf("value receiver: %d %s\n", r.Count, r.Data)
	r.Add(2)
	fmt.Printf("pointer receiver: %d %s\n", r.Count, r.Data)
}

// end::example[]
