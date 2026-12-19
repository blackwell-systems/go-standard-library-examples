package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"fmt"
	"hash"
	"testing"
)

func TestRFC4231(t *testing.T) {
	// RFC 4231 section 4.2, public test-only key.
	key := bytes.Repeat([]byte{0x0b}, 20)
	for _, c := range []struct {
		new  func() hash.Hash
		want string
	}{
		{sha256.New, "b0344c61d8db38535ca8afceaf0bf12b881dc200c9833da726e9376c2e32cff7"},
		{sha512.New, "87aa7cdea5ef619d4ff0b4241a1d6cb02379f4e2ce4ec2787ad0b30545e17cdedaa833b7d6b8a702038b274eaea3f4e4be9d914eeb61f1702e696c203a126854"},
	} {
		h := hmac.New(c.new, key)
		h.Write([]byte("Hi "))
		h.Write([]byte("There"))
		if fmt.Sprintf("%x", h.Sum(nil)) != c.want {
			t.Fatal("vector")
		}
	}
}

func TestAdmission(t *testing.T) {
	key := bytes.Repeat([]byte{1}, 32)
	other := bytes.Repeat([]byte{2}, 32)
	body := []byte("oak")
	mac := tag(key, body)
	if !valid(key, body, mac) || valid(other, body, mac) || valid(key, []byte("elm"), mac) || valid(key, body, mac[:31]) {
		t.Fatal("authentication")
	}
	mac[0] ^= 1
	if valid(key, body, mac) {
		t.Fatal("changed tag")
	}
}

func TestSubtleDomains(t *testing.T) {
	if subtle.ConstantTimeCompare([]byte("ab"), []byte("ab")) != 1 || subtle.ConstantTimeCompare([]byte("ab"), []byte("a")) != 0 {
		t.Fatal("compare")
	}
	if subtle.ConstantTimeByteEq(7, 7) != 1 || subtle.ConstantTimeEq(8, 9) != 0 || subtle.ConstantTimeLessOrEq(2, 3) != 1 || subtle.ConstantTimeSelect(1, 4, 9) != 4 {
		t.Fatal("domain controls")
	}
	dst := []byte("old")
	subtle.ConstantTimeCopy(0, dst, []byte("new"))
	if string(dst) != "old" {
		t.Fatal("copy 0")
	}
	subtle.ConstantTimeCopy(1, dst, []byte("new"))
	if string(dst) != "new" {
		t.Fatal("copy 1")
	}
	out := make([]byte, 2)
	if n := subtle.XORBytes(out, []byte{1, 2}, []byte{3, 4}); n != 2 || !bytes.Equal(out, []byte{2, 6}) {
		t.Fatal("xor")
	}
}
