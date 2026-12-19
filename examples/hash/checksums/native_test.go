package main

import (
	"bytes"
	"encoding"
	"hash"
	"hash/adler32"
	"hash/crc32"
	"hash/crc64"
	"testing"
)

func TestAppendAndClone(t *testing.T) {
	factories := []func() hash.Hash{
		func() hash.Hash { return adler32.New() },
		func() hash.Hash { return crc32.NewIEEE() },
		func() hash.Hash { return crc64.New(crc64.MakeTable(crc64.ECMA)) },
	}
	for _, factory := range factories {
		h := factory()
		h.Write([]byte("prefix"))
		state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		prefixed, err := h.(encoding.BinaryAppender).AppendBinary([]byte("id:"))
		if err != nil || len(prefixed) < 3 || string(prefixed[:3]) != "id:" || !bytes.Equal(prefixed[3:], state) {
			t.Fatal("AppendBinary", err)
		}
		c, err := h.(hash.Cloner).Clone()
		if err != nil {
			t.Fatal(err)
		}
		h.Write([]byte("A"))
		c.Write([]byte("B"))
		for _, v := range []struct {
			h hash.Hash
			s string
		}{{h, "prefixA"}, {c, "prefixB"}} {
			want := factory()
			want.Write([]byte(v.s))
			if !bytes.Equal(v.h.Sum(nil), want.Sum(nil)) {
				t.Fatal("clone independence")
			}
		}
	}
}
