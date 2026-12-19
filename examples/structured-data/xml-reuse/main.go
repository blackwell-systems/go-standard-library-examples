package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::reuse[]
type item struct {
	Count int8     `xml:"count"`
	Note  string   `xml:"note"`
	Tags  []string `xml:"tag"`
}

func decodeInto(w io.Writer, inputs ...string) {
	for _, s := range inputs {
		v := item{Count: 9, Note: "old", Tags: []string{"a"}}
		err := xml.Unmarshal([]byte(s), &v)
		fmt.Fprintf(w, "%s\n  %d %q %q range=%t\n", s,
			v.Count, v.Note, v.Tags,
			errors.Is(err, strconv.ErrRange))
	}
}

// end::reuse[]

func run(w io.Writer) error {
	// tag::reuse-inputs[]
	decodeInto(w,
		"<item></item>",
		"<item><count/><note/></item>",
		"<item><note>x</note><tag>b</tag><note>y</note></item>",
		"<item><note>new</note><count>128</count></item>",
	)
	// end::reuse-inputs[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
