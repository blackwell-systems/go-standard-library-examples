package main

import (
	"fmt"
	"testing"
)

func TestFormatter(t *testing.T) {
	for _, tc := range []struct{ got, want string }{
		{fmt.Sprintf("%+8.2v", traced(7)), "%+8.2v value=7 width=8/true precision=2/true plus=true"},
		{fmt.Sprintf("%v", traced(7)), "%v value=7 width=0/false precision=0/false plus=false"},
		{fmt.Sprintf("%6v|%-6v|%04d|%x", ticket(7), ticket(7), ticket(7), ticket(31)), "   T-7|T-7   |0007|1f"},
		{fmt.Sprintf("%.2s|%q", ticket(7), ticket(65)), "T-|'A'"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q; want %q", tc.got, tc.want)
		}
	}
}
