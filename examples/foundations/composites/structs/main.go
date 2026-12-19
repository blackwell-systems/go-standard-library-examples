package main

import "fmt"

// tag::types[]
type Location struct {
	Row, Column int
}

type Record struct {
	ID int `json:"id"`
	Location
	Header [4]byte
}

// end::types[]

// tag::example[]
func main() {
	a := Record{ID: 7, Header: [4]byte{1, 2}}
	b := a
	b.Row = 3
	b.Header[0] = 9
	fmt.Println("original:", a.ID, a.Row, a.Header)
	fmt.Println("copy:", b.ID, b.Row, b.Header)
	fmt.Println("equal:", a == b)
	fmt.Println("promoted key:", Record{ID: 8, Row: 2})
}

// end::example[]
