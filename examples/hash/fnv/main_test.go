package main

import (
	"bytes"
	"encoding"
	"encoding/hex"
	"hash"
	"hash/fnv"
	"math/big"
	"testing"
)

func number(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 16)
	if !ok {
		panic("invalid constant")
	}
	return n
}

func reference(p []byte, width int, a bool) []byte {
	offsets := map[int]string{32: "811c9dc5", 64: "cbf29ce484222325", 128: "6c62272e07bb014262b821756295c58d"}
	primes := map[int]string{32: "1000193", 64: "100000001b3", 128: "1000000000000000000013b"}
	h, prime := number(offsets[width]), number(primes[width])
	modulus := new(big.Int).Lsh(big.NewInt(1), uint(width))
	for _, v := range p {
		b := big.NewInt(int64(v))
		if a {
			h.Xor(h, b)
		}
		h.Mul(h, prime).Mod(h, modulus)
		if !a {
			h.Xor(h, b)
		}
	}
	return h.FillBytes(make([]byte, width/8))
}

func factories() []func() hash.Hash {
	return []func() hash.Hash{
		func() hash.Hash { return fnv.New32() }, func() hash.Hash { return fnv.New32a() },
		func() hash.Hash { return fnv.New64() }, func() hash.Hash { return fnv.New64a() },
		fnv.New128, fnv.New128a,
	}
}

func TestArithmetic(t *testing.T) {
	vectors := []string{"b6fa7167", "4f9f2cab", "7b495389bdbdd4c7", "a430d84680aabd0b", "", "e3e1efd54283d94f7081314b599d31b3"}
	// Independent arithmetic is used for every width; fixed known vectors
	// for the 32- and 64-bit variants and FNV-1a-128 are extra controls.
	for i, makeHash := range factories() {
		for _, p := range [][]byte{nil, []byte("hello"), bytes.Repeat([]byte{255}, 130)} {
			h := makeHash()
			want := reference(p, 8*h.Size(), i%2 == 1)
			for j := 0; j <= len(p); j++ {
				h.Reset()
				h.Write(p[:j])
				h.Write(p[j:])
				if !bytes.Equal(h.Sum(nil), want) {
					t.Fatal(i, j)
				}
			}
		}
		if i != 4 {
			h := makeHash()
			h.Write([]byte("hello"))
			if hex.EncodeToString(h.Sum(nil)) != vectors[i] {
				t.Fatal(i, hex.EncodeToString(h.Sum(nil)))
			}
		}
	}
}

func TestResume(t *testing.T) {
	for i, makeHash := range factories() {
		h, restored := makeHash(), makeHash()
		h.Write([]byte("prefix"))
		state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		if err = restored.(encoding.BinaryUnmarshaler).UnmarshalBinary(state); err != nil {
			t.Fatal(err)
		}
		h.Write([]byte("A"))
		restored.Write([]byte("B"))
		if !bytes.Equal(h.Sum(nil), reference([]byte("prefixA"), 8*h.Size(), i%2 == 1)) || !bytes.Equal(restored.Sum(nil), reference([]byte("prefixB"), 8*h.Size(), i%2 == 1)) {
			t.Fatal("independent state")
		}
		before := restored.Sum(nil)
		if restored.(encoding.BinaryUnmarshaler).UnmarshalBinary(state[:len(state)-1]) == nil || !bytes.Equal(before, restored.Sum(nil)) {
			t.Fatal("malformed state")
		}
	}
}
