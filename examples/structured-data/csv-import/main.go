package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

// tag::import[]
type stock struct {
	ID    int
	Label string
}

func parseStock(r io.Reader) (list []stock, err error) {
	cr := csv.NewReader(r)
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if !slices.Equal(header, []string{"id", "label"}) {
		return nil, fmt.Errorf("unexpected header %q", header)
	}
	for {
		row, err := cr.Read()
		if err == io.EOF {
			return list, nil
		}
		if err != nil {
			return nil, err
		}
		id, err := strconv.Atoi(row[0])
		if err != nil {
			line, _ := cr.FieldPos(0)
			return nil, fmt.Errorf("line %d: id: %w", line, err)
		}
		list = append(list, stock{ID: id, Label: row[1]})
	}
}

// end::import[]

// tag::bounded[]
const maxImport = 1 << 20

func importStock(r io.Reader) ([]stock, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxImport+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImport {
		return nil, errors.New("import too large")
	}
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	return parseStock(bytes.NewReader(data))
}

// end::bounded[]

func run(w io.Writer) error {
	// tag::import-use[]
	for _, s := range []string{
		"\uFEFFid,label\r\n7,\"north, upper\"\r\n8,south\r\n",
		"id,label\n7,north\n8\n",
		"id,label\n7,north\nx,south\n",
	} {
		list, err := importStock(strings.NewReader(s))
		fmt.Fprintf(w, "%+v %v\n", list, err)
	}
	list, err := parseStock(strings.NewReader("\uFEFFid,label\n"))
	fmt.Fprintf(w, "%+v %v\n", list, err)
	// end::import-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
