package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"strings"
)

// tag::source[]
type source struct {
	*strings.Reader
	route *string
}

func (s source) WriteTo(w io.Writer) (int64, error) {
	*s.route = "WriteTo"
	return s.Reader.WriteTo(w)
}

// end::source[]

// tag::destination[]
type destination struct {
	*bytes.Buffer
	route *string
}

func (d destination) ReadFrom(r io.Reader) (int64, error) {
	*d.route = "ReadFrom"
	return d.Buffer.ReadFrom(r)
}

// end::destination[]

// tag::wrappers[]
type readerOnly struct{ io.Reader }
type writerOnly struct{ io.Writer }

// end::wrappers[]

// tag::transfer[]
func transfer(useSource, useDestination bool) (string, string, error) {
	route := "Read/Write"
	buf := new(bytes.Buffer)
	src := source{strings.NewReader("ABCD"), &route}
	dst := destination{buf, &route}
	var r io.Reader = src
	var w io.Writer = dst
	if !useSource {
		r = readerOnly{r}
	}
	if !useDestination {
		w = writerOnly{w}
	}
	_, err := io.CopyBuffer(w, r, make([]byte, 2))
	return route, buf.String(), err
}

// end::transfer[]

// tag::example[]
func main() {
	for _, mode := range [][2]bool{
		{true, true}, {false, true}, {true, false}, {false, false},
	} {
		route, data, err := transfer(mode[0], mode[1])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("source=%t destination=%t: %s %q\n",
			mode[0], mode[1], route, data)
	}
}

// end::example[]
