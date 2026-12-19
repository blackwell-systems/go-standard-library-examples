package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// tag::types[]
type Namer interface{ Name() string }
type Renamer interface{ Rename(string) }
type Named interface {
	Namer
	Renamer
}

type Record struct{ Label string }

func (r Record) Name() string     { return r.Label }
func (r *Record) Rename(s string) { r.Label = s }

type Entry struct{ Record }
type Shared struct{ *Record }
type Wrapper struct{ inner *Record }

func (w Wrapper) Name() string { return w.inner.Name() }

var _ Namer = Entry{}
var _ Named = (*Entry)(nil)
var _ Named = Shared{}
var _ Namer = Wrapper{}

// end::types[]

// tag::example[]
type Meeting struct {
	time.Time
	Room string
}

func main() {
	e := Entry{Record{"first"}}
	e.Rename("second")
	fmt.Println("embedded:", e.Name())
	s := Shared{&e.Record}
	var n Named = s
	n.Rename("third")
	fmt.Println("shared:", e.Name(), n.Name())
	w := Wrapper{inner: &e.Record}
	fmt.Println("forwarded:", w.Name())
	start := time.Date(2026, 5, 4, 9, 30, 0, 0, time.UTC)
	data, err := json.Marshal(Meeting{Time: start, Room: "Oak"})
	fmt.Println("marshaled:", string(data), err)
}

// end::example[]
