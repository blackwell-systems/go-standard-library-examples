package main

import "fmt"

// tag::types[]
type Key struct {
	Region string
	ID     int
}

type Record struct {
	Count int
}

// end::types[]

// tag::example[]
func main() {
	key := Key{Region: "west", ID: 7}
	records := map[Key]Record{key: {Count: 2}}
	r := records[key]
	r.Count++
	fmt.Println("before write:", records[key].Count)
	records[key] = r
	fmt.Println("after write:", records[key].Count)
	seen := map[Key]struct{}{key: {}}
	_, ok := seen[key]
	fmt.Println("membership:", ok)
}

// end::example[]
