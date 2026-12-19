package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

// tag::hardware[]
func hardwareKey(raw string) (string, error) {
	addr, err := net.ParseMAC(raw)
	if err != nil {
		return "", err
	}
	return addr.String(), nil
}

// end::hardware[]

func run(w io.Writer) error {
	// tag::hardware-use[]
	for _, s := range []string{
		"00:00:5e:00:53:01", "00-00-5E-00-53-01", "0000.5e00.5301",
		"02:00:5e:10:00:00:00:01", "0:0:5e:0:53:1",
	} {
		key, err := hardwareKey(s)
		if err != nil {
			fmt.Fprintln(w, err)
			continue
		}
		fmt.Fprintln(w, s, "->", key)
	}
	// end::hardware-use[]

	// tag::flags[]
	flags := net.FlagUp | net.FlagLoopback
	fmt.Fprintln(w, flags, flags&net.FlagLoopback != 0,
		flags&net.FlagMulticast != 0)
	// end::flags[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
