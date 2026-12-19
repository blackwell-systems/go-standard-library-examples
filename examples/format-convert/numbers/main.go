package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::port[]
func parsePort(text string) (uint16, error) {
	n, err := strconv.ParseUint(text, 10, 16)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, errors.New("port must be nonzero")
	}
	return uint16(n), nil
}

// end::port[]

// tag::classify[]
func classify(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, strconv.ErrSyntax):
		return "syntax"
	case errors.Is(err, strconv.ErrRange):
		return "range"
	default:
		return "other"
	}
}

// end::classify[]

// tag::append-fields[]
func appendFields(dst []byte, port uint16, secure bool) []byte {
	dst = append(dst, "port="...)
	dst = strconv.AppendUint(dst, uint64(port), 10)
	dst = append(dst, " secure="...)
	return strconv.AppendBool(dst, secure)
}

// end::append-fields[]

// tag::base[]
func bases(text string) (int64, error) {
	return strconv.ParseInt(text, 0, 32)
}

// end::base[]

func run(w io.Writer) error {
	for _, text := range []string{"443", "65536", "-1", "0"} {
		n, err := parsePort(text)
		if _, e := fmt.Fprintf(w, "%q: %d %s\n", text, n, classify(err)); e != nil {
			return e
		}
	}
	n, err := bases("0x1_f")
	if err != nil {
		return err
	}
	secure, err := strconv.ParseBool("TRUE")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "base zero: %d\n%s\n", n, appendFields(nil, 443, secure))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
