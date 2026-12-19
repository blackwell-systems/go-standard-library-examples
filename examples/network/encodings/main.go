package main

import (
	"fmt"
	"io"
	"net/netip"
	"os"
)

func run(w io.Writer) error {
	// tag::encodings[]
	var none netip.Addr
	endpoint := netip.MustParseAddrPort("192.0.2.9:258")
	for _, v := range []interface {
		String() string
		MarshalText() ([]byte, error)
		MarshalBinary() ([]byte, error)
	}{none, endpoint, netip.MustParsePrefix("192.0.2.9/24")} {
		text, err := v.MarshalText()
		if err != nil {
			return err
		}
		wire, err := v.MarshalBinary()
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s: text %q, binary %x\n", v, text, wire)
	}
	// end::encodings[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
