package main

import (
	"strings"
	"testing"
)

func TestTitle(t *testing.T) {
	//lint:ignore SA1019 the deprecated result is the subject
	if got := strings.Title("don't stop"); got != "Don'T Stop" {
		t.Fatal(got)
	}
	if got := strings.ToTitle("don't"); got != "DON'T" {
		t.Fatal(got)
	}
}
