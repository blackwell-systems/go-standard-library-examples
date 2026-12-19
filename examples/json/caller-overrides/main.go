package main

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::caller-marshal[]
type Code int

func codeMarshal() *jsonv2.Marshalers {
	return jsonv2.MarshalToFunc(func(e *jsontext.Encoder,
		v Code) error {
		return e.WriteToken(jsontext.String(strconv.Itoa(int(v))))
	})
}

// end::caller-marshal[]

// tag::caller-unmarshal[]
func codeUnmarshal() *jsonv2.Unmarshalers {
	return jsonv2.UnmarshalFromFunc(func(d *jsontext.Decoder,
		v *Code) error {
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
		*v = Code(n)
		return nil
	})
}

// end::caller-unmarshal[]

func run(w io.Writer) error {
	// tag::caller-use[]
	data, err := jsonv2.Marshal(Code(7),
		jsonv2.WithMarshalers(codeMarshal()))
	if err != nil {
		return err
	}
	var got Code
	if err := jsonv2.Unmarshal(data, &got,
		jsonv2.WithUnmarshalers(codeUnmarshal())); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "custom=%s value=%d\n", data, got)
	// end::caller-use[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
