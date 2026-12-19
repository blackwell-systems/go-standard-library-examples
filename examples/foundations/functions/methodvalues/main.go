package main

import "fmt"

// tag::types[]
type Counter int

func (c Counter) Value() int { return int(c) }
func (c *Counter) Add(n int) { *c += Counter(n) }

// end::types[]

// tag::example[]
func main() {
	c := Counter(2)
	read := c.Value
	add := c.Add
	c = 5
	add(3)
	fmt.Println("saved value:", read())
	fmt.Println("saved pointer:", c)
	value := Counter.Value
	update := (*Counter).Add
	update(&c, 2)
	fmt.Println("explicit receiver:", value(c))
}

// end::example[]
