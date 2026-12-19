package main

import (
	"bytes"
	"errors"
	"math/big"
	"math/rand"
	"os"
	"testing"
)

func gcd(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func mod(a, m int64) int64 {
	r := a % m
	if r < 0 {
		r += m
	}
	return r
}
func TestPowerAndInverse(t *testing.T) {
	for a := int64(-16); a <= 16; a++ {
		for m := int64(2); m <= 31; m++ {
			x, mm := big.NewInt(a), big.NewInt(m)
			want := int64(1)
			for e := int64(0); e <= 12; e++ {
				if got := new(big.Int).Exp(x, big.NewInt(e), mm); got.Int64() != want {
					t.Fatal(a, m, e, got, want)
				}
				want = mod(want*a, m)
			}
			// Search every residue instead of using an extended Euclidean oracle.
			inv := int64(-1)
			for r := int64(0); r < m; r++ {
				if mod(a*r, m) == 1 {
					inv = r
					break
				}
			}
			dst := big.NewInt(777)
			got := dst.ModInverse(x, mm)
			if inv < 0 {
				if got != nil || dst.Int64() != 777 {
					t.Fatal(a, m, got, dst)
				}
			} else if got != dst || got.Int64() != inv {
				t.Fatal(a, m, got, inv)
			}
			// Normalize the base explicitly before a negative exponent.
			// Raw negative-base behavior is separately investigated.
			negative := new(big.Int).Exp(big.NewInt(mod(a, m)), big.NewInt(-1), mm)
			if inv < 0 {
				if negative != nil {
					t.Fatal(a, m, negative)
				}
			} else if negative == nil || negative.Int64() != inv {
				t.Fatal(a, m, negative, inv)
			}
		}
	}
}
func TestBezout(t *testing.T) {
	for a := int64(-20); a <= 20; a++ {
		for b := int64(-20); b <= 20; b++ {
			var x, y big.Int
			g := new(big.Int).GCD(&x, &y, big.NewInt(a), big.NewInt(b))
			if g.Int64() != gcd(a, b) || a*x.Int64()+b*y.Int64() != g.Int64() {
				t.Fatal(a, b, g, &x, &y)
			}
		}
	}
}
func prime(n int64) bool {
	if n < 2 {
		return false
	}
	for d := int64(2); d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}
func TestPrimeAndResidues(t *testing.T) {
	for n := int64(0); n <= 1024; n++ {
		if big.NewInt(n).ProbablyPrime(8) != prime(n) {
			t.Fatal(n)
		}
	}
	for p := int64(3); p <= 47; p += 2 {
		if !prime(p) {
			continue
		}
		for a := int64(-p); a <= p; a++ {
			residue := false
			for r := int64(0); r < p; r++ {
				if mod(r*r, p) == mod(a, p) {
					residue = true
					break
				}
			}
			want := 0
			if mod(a, p) != 0 {
				want = -1
				if residue {
					want = 1
				}
			}
			if big.Jacobi(big.NewInt(a), big.NewInt(p)) != want {
				t.Fatal(a, p, want)
			}
			dst := big.NewInt(777)
			root := dst.ModSqrt(big.NewInt(a), big.NewInt(p))
			if residue {
				if root == nil || mod(root.Int64()*root.Int64(), p) != mod(a, p) {
					t.Fatal(a, p, root)
				}
			} else if root != nil || dst.Int64() != 777 {
				t.Fatal(a, p, root, dst)
			}
		}
	}
}
func TestBoundedRand(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for _, n := range []int64{1, 2, 3, 17, 257} {
		bound := big.NewInt(n)
		for k := 0; k < 100; k++ {
			got := new(big.Int).Rand(r, bound)
			if got.Sign() < 0 || got.Cmp(bound) >= 0 {
				t.Fatal(n, got)
			}
		}
	}
	// Range checks are not a test of distribution quality or security.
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

type failingWriter struct {
	failAt, calls int
	err           error
}

func (w *failingWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == w.failAt {
		return 0, w.err
	}
	return len(p), nil
}
func TestWriteErrors(t *testing.T) {
	sentinel := errors.New("injected writer failure")
	for k := 1; k <= 1; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
