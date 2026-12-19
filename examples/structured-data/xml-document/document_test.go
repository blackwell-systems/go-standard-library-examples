package main

import (
	"strings"
	"testing"
)

func TestReadRecord(t *testing.T) {
	const doc = `<record id="7"/>`
	for _, s := range []string{
		doc,
		"\uFEFF" + doc,
		"<?xml version=\"1.0\"?>\n<!-- c -->\n" + doc + "\n",
		doc + strings.Repeat(" ", maxDocument-len(doc)),
	} {
		if rec, err := readRecord(strings.NewReader(s)); err != nil || rec.ID != 7 {
			t.Fatalf("%.40q: %v %v", s, rec, err)
		}
	}
	for _, s := range []string{
		"",
		"text",
		doc + "x",
		"\u00a0" + doc,
		doc + doc,
		"<record id=\"7\"><a b=\"1\" b=\"2\"/></record>",
		`<record xmlns:p="u" xmlns:q="u" id="7" p:a="1" q:a="2"/>`,
		"<record id=\"7\">",
		"<other/>",
		"<record id=\"x\"/>",
		doc + strings.Repeat(" ", maxDocument-len(doc)+1),
	} {
		if rec, err := readRecord(strings.NewReader(s)); err == nil || rec != (record{}) {
			t.Fatalf("accepted %.60q: %v", s, rec)
		}
	}
}
