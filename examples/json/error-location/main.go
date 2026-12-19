package main

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::describe[]
func describe(err error) string {
	if e, ok := errors.AsType[*jsonv2.SemanticError](err); ok {
		return fmt.Sprintf(
			"semantic offset=%d pointer=%s unknown=%t",
			e.ByteOffset, e.JSONPointer,
			errors.Is(err, jsonv2.ErrUnknownName))
	}
	if e, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		return fmt.Sprintf(
			"syntactic offset=%d pointer=%s duplicate=%t",
			e.ByteOffset, e.JSONPointer,
			errors.Is(err, jsontext.ErrDuplicateName))
	}
	return fmt.Sprint(err)
}

// end::describe[]

func run(w io.Writer) error {
	// tag::describe-use[]
	var nested map[string]map[string][]int
	var record struct {
		N int `json:"n"`
	}
	for _, in := range []struct {
		data string
		dst  any
	}{
		{`{"a/b":{"m~n":[1,"x"]}}`, &nested},
		{`{"n":1,"n":2}`, &record},
		{`{"n":1,"x/y":2}`, &record},
	} {
		err := jsonv2.Unmarshal([]byte(in.data), in.dst,
			jsonv2.RejectUnknownMembers(true))
		fmt.Fprintf(w, "%s\n  %s\n", in.data, describe(err))
	}
	// end::describe-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
