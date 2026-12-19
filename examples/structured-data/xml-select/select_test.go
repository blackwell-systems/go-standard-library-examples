package main

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestCountsRejectsBadNumber(t *testing.T) {
	const input = `<stock xmlns="urn:stock"><item>1</item><item>x</item></stock>`
	list, err := counts(xml.NewDecoder(strings.NewReader(input)))
	if err == nil || list != nil {
		t.Fatal(list, err)
	}
}
