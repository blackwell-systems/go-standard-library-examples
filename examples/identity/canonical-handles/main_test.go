package main

import (
	"bytes"
	"crypto/rand"
	"math"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"unique"
	"unsafe"
)

func TestCanonicalEquality(t *testing.T) {
	equal, distinct := canonicalEquality()
	if !equal || !distinct {
		t.Fatal(equal, distinct)
	}
	type key struct {
		Region string
		Count  int
	}
	a := unique.Make(key{strings.Clone("west"), 3})
	b := unique.Make(key{strings.Clone("west"), 3})
	c := unique.Make(key{"west", 4})
	if a != b || a == c || a.Value() != (key{"west", 3}) {
		t.Fatal("record canonicalization")
	}
	type named string
	if reflect.TypeOf(unique.Make(named("west"))) ==
		reflect.TypeOf(unique.Make("west")) {
		t.Fatal("distinct handle types")
	}
	if unique.Make(struct{}{}) != unique.Make(struct{}{}) {
		t.Fatal("equal zero-sized values")
	}
}

func TestShallowValue(t *testing.T) {
	name, rank := sharedField()
	if name != "west" || rank != 2 {
		t.Fatal(name, rank)
	}
}

func TestNonreflexiveAndSignedZero(t *testing.T) {
	a := unique.Make(math.NaN())
	b := unique.Make(math.NaN())
	c := a
	if a == b || a != c || !math.IsNaN(a.Value()) {
		t.Fatal("pinned NaN handle behavior")
	}
	positive := unique.Make(0.0)
	negative := unique.Make(math.Copysign(0, -1))
	if positive != negative || positive.Value() != 0 ||
		negative.Value() != 0 {
		t.Fatal("equal signed zero values")
	}
	// The retained representation is not a public guarantee.
	if math.Signbit(positive.Value()) != math.Signbit(negative.Value()) {
		t.Fatal("equal handles expose the same canonical value")
	}
}

func TestPinnedPanics(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{"zero handle", func() {
			var h unique.Handle[string]
			_ = h.Value()
		}},
		{"dynamic uncomparable", func() {
			_ = unique.Make[any]([]int{1})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			tc.fn()
		})
	}
}

func TestConcurrentCanonicalization(t *testing.T) {
	var wg sync.WaitGroup
	const n = 16
	var results [n]unique.Handle[string]
	for i := range results {
		wg.Go(func() {
			h := unique.Make(strings.Clone("shared"))
			if h.Value() != "shared" {
				t.Error("unexpected value")
			}
			results[i] = h
		})
	}
	wg.Wait()
	for _, h := range results {
		if h != results[0] {
			t.Fatal("distinct canonical handles")
		}
	}
}

func TestStringsAreCopied(t *testing.T) {
	// A new name on each run, so that no earlier entry is found.
	long := rand.Text() + strings.Repeat("x", 4096)
	name := long[:30]
	data := func(s string) *byte { return unsafe.StringData(s) }
	type key struct{ Name string }
	if data(unique.Make(key{name}).Value().Name) == data(name) {
		t.Fatal("string field shares the original storage")
	}
	type boxed struct{ Name any }
	if data(unique.Make(boxed{name}).Value().Name.(string)) != data(name) {
		t.Fatal("string in an interface field was copied")
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
