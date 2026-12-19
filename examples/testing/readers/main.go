package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing/iotest"
)

// tag::count[]
// countLossy ignores bytes that arrive together with an error.
func countLossy(r io.Reader) (int, error) {
	total := 0
	buf := make([]byte, 4)
	for {
		n, err := r.Read(buf)
		if err == io.EOF {
			return total, nil
		}
		if err != nil {
			return total, err
		}
		total += n
	}
}

// end::count[]

// count adds the bytes before it looks at the error.
func count(r io.Reader) (int, error) {
	total := 0
	buf := make([]byte, 4)
	for {
		n, err := r.Read(buf)
		total += n
		if err == io.EOF {
			return total, nil
		}
		if err != nil {
			return total, err
		}
	}
}

func run(w io.Writer) error {
	// tag::wrappers[]
	const data = "oak\nash\n"
	fail := func(io.Reader) io.Reader {
		return iotest.ErrReader(errors.New("disk failure"))
	}
	for _, v := range []struct {
		name string
		wrap func(io.Reader) io.Reader
	}{
		{"OneByteReader", iotest.OneByteReader},
		{"HalfReader", iotest.HalfReader},
		{"DataErrReader", iotest.DataErrReader},
		{"TimeoutReader", iotest.TimeoutReader},
		{"ErrReader", fail},
	} {
		a, errA := countLossy(v.wrap(strings.NewReader(data)))
		b, errB := count(v.wrap(strings.NewReader(data)))
		fmt.Fprintln(w, v.name, a, errA, b, errB)
	}
	// end::wrappers[]

	// tag::truncate[]
	var b strings.Builder
	n, err := io.WriteString(iotest.TruncateWriter(&b, 3), data)
	fmt.Fprintf(w, "TruncateWriter %d %v %q\n", n, err, b.String())
	// end::truncate[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
