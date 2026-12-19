package main

import (
	"math/big"
	"testing"
)

// Source candidate for Go 1.27.4 only. Independent bounded integer oracle.
func roundedQuotient(a, b int64, mode big.RoundingMode) (int64, int64) {
	q, r := a/b, a%b
	if r == 0 {
		return q, r
	}
	negative := (a < 0) != (b < 0)
	step := int64(1)
	if negative {
		step = -1
	}
	mag := func(v int64) int64 {
		if v < 0 {
			return -v
		}
		return v
	}
	switch mode {
	case big.Floor:
		if negative {
			q--
		}
	case big.Ceil:
		if !negative {
			q++
		}
	case big.Round:
		if 2*mag(r) > mag(b) || 2*mag(r) == mag(b) && q%2 != 0 {
			q += step
		}
	}
	return q, a - b*q
}
func TestDividePolicies127(t *testing.T) {
	scale := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 97), big.NewInt(13))
	for a := int64(-30); a <= 30; a++ {
		for b := int64(-15); b <= 15; b++ {
			if b == 0 {
				continue
			}
			for _, m := range []big.RoundingMode{big.Trunc, big.Floor, big.Round, big.Ceil} {
				wantQ, wantR := roundedQuotient(a, b, m)
				for _, factor := range []*big.Int{big.NewInt(1), scale} {
					x := new(big.Int).Mul(big.NewInt(a), factor)
					y := new(big.Int).Mul(big.NewInt(b), factor)
					wr := new(big.Int).Mul(big.NewInt(wantR), factor)
					q, r := new(big.Int), new(big.Int)
					qOut, rOut := q.Divide(x, y, r, m)
					if qOut != q || rOut != r || q.Cmp(big.NewInt(wantQ)) != 0 || r.Cmp(wr) != 0 {
						t.Fatal(a, b, m, q, r, wantQ, wr)
					}
					if new(big.Int).Add(new(big.Int).Mul(y, q), r).Cmp(x) != 0 {
						t.Fatal("reconstruction", a, b, m)
					}
					qOut, rOut = q.Divide(x, y, nil, m)
					if qOut != q || rOut != nil || q.Int64() != wantQ {
						t.Fatal("nil remainder", a, b, m)
					}
					var noQ *big.Int
					qOut, rOut = noQ.Divide(x, y, r, m)
					if qOut != nil || rOut != r || r.Cmp(wr) != 0 {
						t.Fatal("nil quotient", a, b, m)
					}
					qOut, rOut = noQ.Divide(x, y, nil, m)
					if qOut != nil || rOut != nil {
						t.Fatal("nil outputs", a, b, m)
					}
					// Output aliases dividend, distinct remainder. Keep the known r==y
					// candidate discrepancy in the separate pinned diagnostic review.
					qOut, rOut = x.Divide(x, y, r, m)
					if qOut != x || rOut != r || x.Int64() != wantQ || r.Cmp(wr) != 0 {
						t.Fatal("alias dividend", a, b, m)
					}
				}
			}
		}
	}
}
