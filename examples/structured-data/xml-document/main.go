package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type record struct {
	XMLName xml.Name `xml:"record"`
	ID      int      `xml:"id,attr"`
}

// tag::check-document[]
func checkDocument(d *xml.Decoder) error {
	depth, roots := 0, 0
	for {
		t, err := d.Token()
		if err == io.EOF && roots == 1 {
			return nil
		}
		if err == io.EOF {
			return errors.New("want one root element")
		}
		if err != nil {
			return err
		}
		switch t := t.(type) {
		case xml.StartElement:
			if depth++; depth == 1 {
				roots++
			}
			if repeated(t.Attr) {
				return errors.New("repeated attribute")
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.Trim(t, " \t\r\n")) > 0 {
				return errors.New("text outside the root")
			}
		}
	}
}

// end::check-document[]

// tag::repeated[]
func repeated(attrs []xml.Attr) bool {
	seen := make(map[xml.Name]bool)
	for _, a := range attrs {
		if seen[a.Name] {
			return true
		}
		seen[a.Name] = true
	}
	return false
}

// end::repeated[]

// tag::read-record[]
const maxDocument = 1 << 20

func readRecord(r io.Reader) (record, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxDocument+1))
	if err != nil {
		return record{}, err
	}
	if len(data) > maxDocument {
		return record{}, errors.New("document too large")
	}
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	d := xml.NewDecoder(bytes.NewReader(data))
	if err := checkDocument(d); err != nil {
		return record{}, err
	}
	var rec record
	if err := xml.Unmarshal(data, &rec); err != nil {
		return record{}, err
	}
	return rec, nil
}

// end::read-record[]

func run(w io.Writer) error {
	// tag::document-inputs[]
	for _, s := range []string{
		`<record id="7"/>`,
		`<record id="7" id="8"/>`,
		`<record id="7"/><record id="8"/>`,
		`note <record id="7"/>`,
		`<record id="7"/><`,
		`<!-- empty -->`,
	} {
		var loose record
		err := xml.Unmarshal([]byte(s), &loose)
		fmt.Fprintf(w, "%s\n  Unmarshal:  id=%d err=%v\n",
			s, loose.ID, err)
		rec, err := readRecord(strings.NewReader(s))
		fmt.Fprintf(w, "  readRecord: id=%d err=%v\n", rec.ID, err)
	}
	// end::document-inputs[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
