package main

import (
	"fmt"
	"testing"
)

func TestDispatch(t *testing.T) {
	r := reading(7)
	for _, tc := range []struct{ got, want string }{
		{fmt.Sprint(r), "error=7"},
		{fmt.Sprintf("%#v", r), "reading(7)"},
		{fmt.Sprintf("%d", r), "7"},
		{fmt.Sprintf("%s", r), "error=7"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q; want %q", tc.got, tc.want)
		}
	}
}
