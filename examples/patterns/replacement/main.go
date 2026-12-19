package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
)

// tag::expansion[]
var setting = regexp.MustCompile(`(?P<key>[a-z]+)=(\d+)`)

func showTemplates(w io.Writer) {
	for _, template := range []string{
		"${key}:$2", "$2x", "${2}x", "costs $5.00", "costs $$5.00",
	} {
		fmt.Fprintf(w, "%-14q expanded=%-13q literal=%q\n", template,
			setting.ReplaceAllString("port=42", template),
			setting.ReplaceAllLiteralString("port=42", template))
	}
}

// end::expansion[]

// tag::checked[]
// rewritePorts changes name=port to name:port and rejects a port
// that does not fit in 16 bits.
func rewritePorts(src string) (string, error) {
	var out []byte
	end := 0
	for _, m := range setting.FindAllStringSubmatchIndex(src, -1) {
		port := src[m[4]:m[5]]
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return "", fmt.Errorf("port at byte %d is too large", m[4])
		}
		out = append(out, src[end:m[0]]...)
		out = setting.ExpandString(out, "${key}:$2", src, m)
		end = m[1]
	}
	return string(append(out, src[end:]...)), nil
}

// end::checked[]

func run(w io.Writer) error {
	showTemplates(w)

	// tag::callback[]
	src := []byte("port=42;")
	joined := setting.ReplaceAllFunc(src, func(match []byte) []byte {
		return slices.Concat(match, []byte("!"))
	})
	fmt.Fprintf(w, "joined:   %s\n", joined)

	appended := setting.ReplaceAllFunc(src, func(match []byte) []byte {
		return append(match, '!')
	})
	fmt.Fprintf(w, "appended: %s\n", appended)
	// end::callback[]

	for _, src := range []string{
		"web=80, api=8080", "web=80, api=99999",
	} {
		out, err := rewritePorts(src)
		fmt.Fprintf(w, "%q %v\n", out, err)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
