package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::append-fields[]
func appendFields(dst []byte, port uint16, secure bool) []byte {
	dst = append(dst, "port="...)
	dst = strconv.AppendUint(dst, uint64(port), 10)
	dst = append(dst, " secure="...)
	return strconv.AppendBool(dst, secure)
}

// end::append-fields[]

func run(w io.Writer) error {
	for _, text := range []string{"TRUE", "0", "yes", " true"} {
		secure, err := strconv.ParseBool(text)
		if err != nil {
			fmt.Fprintf(w, "%-7q %v\n", text, err)
			continue
		}
		fmt.Fprintf(w, "%-7q %s\n", text, appendFields(nil, 443, secure))
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
