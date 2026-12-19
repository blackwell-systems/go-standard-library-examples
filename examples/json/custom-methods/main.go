package main

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::custom-value[]
type Label string

func (v Label) MarshalText() ([]byte, error) {
	return []byte("text:" + string(v)), nil
}

func (v Label) MarshalJSON() ([]byte, error) {
	return json.Marshal("json:" + string(v))
}

// end::custom-value[]

// tag::streaming-methods[]
type Count int

func (v Count) MarshalJSONTo(e *jsontext.Encoder) error {
	return e.WriteToken(jsontext.String(strconv.Itoa(int(v))))
}

func (v *Count) UnmarshalJSONFrom(d *jsontext.Decoder) error {
	tok, err := d.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != jsontext.KindString {
		return fmt.Errorf("expected string")
	}
	n, err := strconv.Atoi(tok.String())
	if err != nil {
		return err
	}
	*v = Count(n)
	return nil
}

// end::streaming-methods[]

func run(w io.Writer) error {
	// tag::custom-use[]
	a, err := json.Marshal(Label("go"))
	if err != nil {
		return err
	}
	b, err := jsonv2.Marshal(Count(7))
	if err != nil {
		return err
	}
	var got Count
	if err := jsonv2.Unmarshal(b, &got); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "label=%s count=%s decoded=%d\n", a, b, got)
	// end::custom-use[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
