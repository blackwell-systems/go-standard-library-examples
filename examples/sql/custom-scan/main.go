package main

import (
	"database/sql/driver"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::custom-type[]
// treeID is stored as text such as "tree:7".
type treeID string

func (t *treeID) Scan(src any) error {
	var text string
	switch v := src.(type) {
	case string:
		text = v
	case []byte:
		text = string(v) // copies the driver's bytes
	default:
		return fmt.Errorf("tree ID from %T", src)
	}
	id, ok := strings.CutPrefix(text, "tree:")
	if !ok || id == "" {
		return fmt.Errorf("invalid tree ID %q", text)
	}
	*t = treeID(id)
	return nil
}

func (t treeID) Value() (driver.Value, error) {
	if t == "" {
		return nil, fmt.Errorf("empty tree ID")
	}
	return "tree:" + string(t), nil
}

// end::custom-type[]

func run(w io.Writer) error {
	// tag::custom-scan[]
	buf := []byte("tree:7")
	var id treeID
	if err := id.Scan(buf); err != nil {
		return err
	}
	copy(buf, "tree:8") // the driver reuses its buffer
	err := id.Scan("shrub:9")
	fmt.Fprintln(w, id, err)

	convert := driver.DefaultParameterConverter.ConvertValue
	for _, arg := range []any{id, (*treeID)(nil), int16(7)} {
		v, err := convert(arg)
		fmt.Fprintf(w, "%T becomes %T %v, %v\n", arg, v, v, err)
	}
	// end::custom-scan[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
