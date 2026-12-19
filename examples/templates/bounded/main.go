package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"text/template"
)

var errLimit = errors.New("rendered output limit")
var errBudget = errors.New("negative output budget")

// tag::budget[]
type stage struct {
	buf bytes.Buffer
	max int
}

func (s *stage) Write(p []byte) (int, error) {
	if len(p) > s.max-s.buf.Len() {
		return 0, errLimit
	}
	return s.buf.Write(p)
}

// end::budget[]

// tag::deliver[]
func render(dst io.Writer, t *template.Template,
	data any, max int,
) error {
	if max < 0 {
		return errBudget
	}
	s := stage{max: max}
	if err := t.Execute(&s, data); err != nil {
		return err
	}
	_, err := s.buf.WriteTo(dst)
	return err
}

// end::deliver[]

func run(w io.Writer) error {
	// tag::bounded-use[]
	t, err := template.New("report").Parse("report: {{.}}\n")
	if err != nil {
		return err
	}
	for _, value := range []string{"oak", "sequoia"} {
		err := render(w, t, value, 12)
		fmt.Fprintln(w, "error:", err)
	}
	// end::bounded-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
