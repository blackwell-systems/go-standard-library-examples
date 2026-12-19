package main

import "fmt"

// tag::example[]
func main() {
	var absent map[string]int
	v, ok := absent["read"]
	fmt.Println("nil:", v, ok, len(absent))
	delete(absent, "read")
	clear(absent)
	counts := make(map[string]int, 4)
	counts["read"] = 0
	v, ok = counts["read"]
	fmt.Println("stored zero:", v, ok)
	counts["write"]++
	alias := counts
	alias["write"]++
	fmt.Println("shared:", counts["write"], len(counts))
	delete(alias, "read")
	clear(alias)
	fmt.Println("cleared:", len(counts), counts == nil)
}

// end::example[]
