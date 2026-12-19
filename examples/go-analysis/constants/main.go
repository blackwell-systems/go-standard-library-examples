package main

import (
	"fmt"
	"go/constant"
	"go/token"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::exact-constant[]
	for _, literal := range []string{
		"18446744073709551616", "42", "0xfg",
	} {
		n := constant.MakeFromLiteral(literal, token.INT, 0)
		v, exact := constant.Uint64Val(n)
		if !exact {
			fmt.Fprintln(w, n.Kind(), n.ExactString(), "no uint64")
			continue
		}
		fmt.Fprintln(w, n.Kind(), n.ExactString(), v)
	}
	// end::exact-constant[]

	// tag::operations[]
	seven, two := constant.MakeInt64(7), constant.MakeInt64(2)
	quotient := constant.BinaryOp(seven, token.QUO, two)
	whole := constant.BinaryOp(seven, token.QUO_ASSIGN, two)
	fmt.Fprintln(w, quotient.Kind(),
		quotient.String(), quotient.ExactString())
	fmt.Fprintln(w, whole.Kind(), whole)
	product := constant.BinaryOp(quotient, token.MUL, two)
	fmt.Fprintln(w, constant.ToInt(quotient), constant.ToInt(product))
	// end::operations[]

	// tag::string-constant-length[]
	for _, v := range []constant.Value{
		constant.MakeString("é"), constant.MakeString("日本"),
		constant.MakeString(""), constant.MakeUnknown(),
	} {
		fmt.Fprintln(w, v, v.Kind(), constant.StringLen(v))
	}
	// end::string-constant-length[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
