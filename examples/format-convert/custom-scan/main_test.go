package main

import (
	"fmt"
	"testing"
)

var _ fmt.Scanner = (*port)(nil)

func TestPort(t *testing.T) {
	for _, tc := range []struct {
		text string
		want port
		ok   bool
	}{
		{"443", 443, true}, {" 65535", 65535, true}, {"0", 80, false},
		{"65536", 80, false}, {"-1", 80, false}, {"bad", 80, false},
	} {
		p := port(80)
		n, err := fmt.Sscan(tc.text, &p)
		if p != tc.want || (err == nil) != tc.ok || (n == 1) != tc.ok {
			t.Fatal(tc, p, n, err)
		}
	}
	p := port(80)
	if n, err := fmt.Sscanf("4439", "%3d", &p); n != 1 || err != nil || p != 443 {
		t.Fatal(n, p, err)
	}
	if n, err := fmt.Sscanf("443", "%x", &p); n != 0 || err == nil || p != 443 {
		t.Fatal(n, p, err)
	}
	var host string
	if n, err := fmt.Sscan("local bad", &host, &p); n != 1 || err == nil || host != "local" || p != 443 {
		t.Fatal(n, host, p, err)
	}
}
