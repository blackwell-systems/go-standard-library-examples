package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"testing/iotest"
)

// tag::frame-first[]
var record = regexp.MustCompile(`^id=(\d+)$`)

func writeIDs(w io.Writer, input io.Reader) error {
	lines := bufio.NewScanner(input)
	for n := 1; lines.Scan(); n++ {
		fields := record.FindStringSubmatch(lines.Text())
		if fields == nil {
			return fmt.Errorf("line %d: invalid record", n)
		}
		if _, err := fmt.Fprintln(w, fields[1]); err != nil {
			return err
		}
	}
	return lines.Err()
}

// end::frame-first[]

// broken supplies text and then fails.
func broken(text string) io.Reader {
	return io.MultiReader(strings.NewReader(text),
		iotest.ErrReader(errors.New("connection lost")))
}

func run(w io.Writer) error {
	// tag::reader-limits[]
	r := strings.NewReader("abcxyz")
	span := regexp.MustCompile("bc").FindReaderIndex(r)
	fmt.Fprintf(w, "match ends at %d, unread bytes: %d\n",
		span[1], r.Len())

	input := bufio.NewReader(broken("id=12"))
	fmt.Fprintf(w, "broken input matches: %t\n",
		record.MatchReader(input))
	// end::reader-limits[]

	// tag::frame-use[]
	for _, input := range []io.Reader{
		strings.NewReader("id=12\nid=x\nid=34\n"),
		broken("id=56\nid=7"),
	} {
		err := writeIDs(w, input)
		fmt.Fprintln(w, "error:", err)
	}
	// end::frame-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
