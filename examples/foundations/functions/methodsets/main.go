package main

import "fmt"

// tag::types[]
type Counter int

func (c Counter) Value() int { return int(c) }
func (c *Counter) Add(n int) { *c += Counter(n) }

type Valuer interface{ Value() int }
type Updater interface{ Add(int) }

var _ Valuer = Counter(0)
var _ Valuer = (*Counter)(nil)
var _ Updater = (*Counter)(nil)

// end::types[]

// tag::example[]
func main() {
	c := Counter(2)
	c.Add(3)
	var r Valuer = c
	var u Updater = &c
	u.Add(4)
	fmt.Println("copied value:", r.Value())
	fmt.Println("current value:", c.Value())
	m := map[string]Counter{"a": 2}
	v := m["a"]
	v.Add(1)
	m["a"] = v
	fmt.Println("map entry:", m["a"].Value())
}

// end::example[]
