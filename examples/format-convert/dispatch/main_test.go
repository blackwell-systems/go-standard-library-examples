package main

import (
	"errors"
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
		{fmt.Sprintf("%+8.2v", traced(r)), "%+8.2v value=7 width=8/true precision=2/true plus=true"},
		{fmt.Sprintf("%v", traced(r)), "%v value=7 width=0/false precision=0/false plus=false"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q; want %q", tc.got, tc.want)
		}
	}
}

func TestWrap(t *testing.T) {
	a, b := errors.New("a"), errors.New("b")
	e := wrap(a, b)
	if !errors.Is(e, a) || !errors.Is(e, b) {
		t.Fatal(e)
	}
	u, ok := e.(interface{ Unwrap() []error })
	if !ok {
		t.Fatal("expected multiple children")
	}
	children := u.Unwrap()
	if len(children) != 2 || children[0] != a || children[1] != b {
		t.Fatal(children)
	}
	if errors.Is(fmt.Errorf("operation: %v", a), a) {
		t.Fatal("display unexpectedly wraps")
	}
}
