package property

import (
	"errors"
	"math/rand"
	"strings"
	"testing"
	"testing/quick"
)

var errSyntax = errors.New("invalid pair")

// tag::pair-contract[]
func parse(s string) (string, string, error) {
	left, right, ok := strings.Cut(s, "|")
	if !ok || left == "" || right == "" ||
		strings.Contains(right, "|") {
		return "", "", errSyntax
	}
	return left, right, nil
}

// end::pair-contract[]

// tag::independent-oracle[]
func valid(s string) bool {
	if len(s) < 3 || s[0] == '|' || s[len(s)-1] == '|' {
		return false
	}
	separators := 0
	for i := range len(s) {
		if s[i] == '|' {
			separators++
		}
	}
	return separators == 1
}

// end::independent-oracle[]

// tag::fuzz-contract[]
func FuzzPair(f *testing.F) {
	for _, s := range []string{
		"oak|ash", "", "|b", "a|", "a|b|c", "a\x00|b",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 64 {
			t.Skip("longer than 64 bytes")
		}
		a, b, err := parse(s)
		if valid(s) {
			if err != nil || a+"|"+b != s {
				t.Fatalf("valid %q: %q %q %v", s, a, b, err)
			}
		} else if !errors.Is(err, errSyntax) ||
			a != "" || b != "" {
			t.Fatalf("invalid %q: %q %q %v", s, a, b, err)
		}
	})
}

// end::fuzz-contract[]

// tag::quick-roundtrip[]
func TestQuickRoundTrip(t *testing.T) {
	property := func(a, b uint16) bool {
		left := string(rune('a' + a%26))
		right := string(rune('a' + b%26))
		x, y, err := parse(left + "|" + right)
		return err == nil && x == left && y == right
	}
	cfg := &quick.Config{
		MaxCount: 100,
		Rand:     rand.New(rand.NewSource(42)),
	}
	if err := quick.Check(property, cfg); err != nil {
		t.Fatal(err)
	}
}

// end::quick-roundtrip[]

// tag::benchmark[]
func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, _, err := parse("oak|ash"); err != nil {
			b.Fatal(err)
		}
	}
}

// end::benchmark[]
