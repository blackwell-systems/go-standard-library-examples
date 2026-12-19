package main

import (
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
)

// tag::prefix-key[]
func prefixKey(p netip.Prefix) (netip.Prefix, error) {
	if !p.IsValid() {
		return netip.Prefix{}, errors.New("invalid prefix")
	}
	return p.Masked(), nil
}

// end::prefix-key[]

func run(w io.Writer) error {
	// tag::prefix-use[]
	host := netip.MustParsePrefix("192.0.2.129/25")
	key, err := prefixKey(host)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, host, key, host == key, host.Overlaps(key))

	rules := []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24"), key}
	for _, s := range []string{
		"192.0.2.9", "192.0.2.129", "192.0.3.1", "::ffff:192.0.2.9",
	} {
		a := netip.MustParseAddr(s)
		fmt.Fprintln(w, a, rules[0].Contains(a), rules[1].Contains(a))
	}
	// end::prefix-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
