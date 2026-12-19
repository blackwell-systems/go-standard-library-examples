package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

// tag::flush-records[]
func writeRecords(dst io.Writer, rows [][]string) error {
	w := csv.NewWriter(dst)
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// end::flush-records[]

func run(w io.Writer) error {
	var dst bytes.Buffer
	outer := bufio.NewWriterSize(&dst, 16)
	if err := writeRecords(outer, [][]string{{"a", "x,y"}}); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "before outer flush=%d\n", dst.Len()); err != nil {
		return err
	}
	if err := outer.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "after outer flush=%q\n", dst.String())
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
