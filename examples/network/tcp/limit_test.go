package main

import (
	"strings"
	"testing"
)

func TestMessageLimit(t *testing.T) {
	for s, ok := range map[string]bool{"": true, "oak": true, "leaf": false} {
		p, err := readMessage(strings.NewReader(s), 3)
		if (err == nil) != ok || ok && string(p) != s {
			t.Errorf("%q: %q, %v", s, p, err)
		}
	}
}
