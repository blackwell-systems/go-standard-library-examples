package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
)

// tag::json-record[]
type record struct {
	Count *big.Int
	Share *big.Rat
	Rate  *big.Float
}

// end::json-record[]

func run(out io.Writer) error {
	w := bufio.NewWriter(out)
	// tag::json-exact-number[]
	count := new(big.Int).Lsh(big.NewInt(1), 64)
	count.Add(count, big.NewInt(1))
	in := record{count, big.NewRat(1, 3), big.NewFloat(0.5)}
	data, err := json.Marshal(in)
	if err != nil {
		return err
	}
	var back record
	if err := json.Unmarshal(data, &back); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s\n%t\n", data, back.Count.Cmp(count) == 0)
	// end::json-exact-number[]
	// tag::json-field-value[]
	var v struct{ Count big.Int } // use *big.Int instead
	v.Count.SetInt64(5)
	byValue, err := json.Marshal(v)
	if err != nil {
		return err
	}
	byPointer, err := json.Marshal(&v)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s %s\n", byValue, byPointer)
	// end::json-field-value[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
