package main

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"os"
)

// tag::show-state[]
func show(w io.Writer, name string, f *big.Float) {
	fmt.Fprintf(w, "%s: %.2f %d %s %s\n",
		name, f, f.Prec(), f.Mode(), f.Acc())
}

// end::show-state[]

func run(out io.Writer) error {
	w := bufio.NewWriter(out)
	// tag::float-text-policy[]
	x := new(big.Float).SetPrec(3).SetMode(big.ToNearestAway)
	x.SetRat(big.NewRat(21, 16))
	show(w, "source", x)
	text, err := x.MarshalText()
	if err != nil {
		return err
	}
	var fromText big.Float
	if err := fromText.UnmarshalText(text); err != nil {
		return err
	}
	show(w, "text "+string(text), &fromText)
	// end::float-text-policy[]
	// tag::float-gob-policy[]
	payload, err := x.GobEncode()
	if err != nil {
		return err
	}
	var restored big.Float
	if err := restored.GobDecode(payload); err != nil {
		return err
	}
	show(w, "gob", &restored)

	low := new(big.Float).SetPrec(2).SetMode(big.ToPositiveInf)
	if err := low.GobDecode(payload); err != nil {
		return err
	}
	show(w, "gob, configured", low)
	// end::float-gob-policy[]
	return w.Flush()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
