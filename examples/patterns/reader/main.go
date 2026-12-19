package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// tag::frame-first[]
func writeIDs(w io.Writer, input io.Reader) error {
	lines := bufio.NewScanner(input)
	re := regexp.MustCompile("^id=(\\d+)$")
	for lines.Scan() {
		fields := re.FindStringSubmatch(lines.Text())
		if fields == nil {
			return fmt.Errorf("invalid record")
		}
		if _, err := fmt.Fprintln(w, fields[1]); err != nil {
			return err
		}
	}
	return lines.Err()
}

// end::frame-first[]

func run(w io.Writer) error {
	return writeIDs(w, strings.NewReader("id=12\nid=34\n"))
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
