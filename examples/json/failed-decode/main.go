package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::failed-decode[]
	type record struct{ A, B, C int }
	for _, data := range []string{
		`{"A":1,"B":"bad","C":3}`,
		`{"A":1,"B":2,"C":`,
	} {
		v1, v2 := record{9, 9, 9}, record{9, 9, 9}
		err1 := json.Unmarshal([]byte(data), &v1)
		err2 := jsonv2.Unmarshal([]byte(data), &v2)
		fmt.Fprintf(w, "%s\n  v1 failed=%t %v\n  v2 failed=%t %v\n",
			data, err1 != nil, v1, err2 != nil, v2)
	}
	// end::failed-decode[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
