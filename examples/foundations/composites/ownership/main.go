package main

import "fmt"

// tag::record[]
type Record struct {
	ID     int
	Header [4]byte
	Data   []byte
	Labels map[string]string
	Count  *int
}

// end::record[]

// tag::clone[]
func clone(r Record) Record {
	out := r
	if r.Data != nil {
		out.Data = make([]byte, len(r.Data))
		copy(out.Data, r.Data)
	}
	if r.Labels != nil {
		out.Labels = make(map[string]string, len(r.Labels))
		for k, v := range r.Labels {
			out.Labels[k] = v
		}
	}
	if r.Count != nil {
		n := *r.Count
		out.Count = &n
	}
	return out
}

// end::clone[]

// tag::example[]
func main() {
	n := 1
	a := Record{
		ID: 7, Header: [4]byte{1, 2}, Data: []byte("AB"),
		Labels: map[string]string{"state": "new"}, Count: &n,
	}
	b := a
	b.ID = 8
	b.Header[0] = 9
	b.Data[0] = 'X'
	b.Labels["state"] = "seen"
	*b.Count = 2
	show("original", a)
	show("assigned", b)
	c := clone(a)
	c.Data[0] = 'Y'
	c.Labels["state"] = "done"
	*c.Count = 3
	show("original", a)
	show("cloned", c)
}

// end::example[]

// tag::show[]
func show(label string, r Record) {
	fmt.Printf("%s: %d %v %s %s %d\n", label, r.ID,
		r.Header, r.Data, r.Labels["state"], *r.Count)
}

// end::show[]
