package main

import (
	"bytes"
	"encoding"
	"encoding/binary"
	"hash"
	"hash/adler32"
	"hash/crc32"
	"hash/crc64"
	"testing"
)

func slowAdler(p []byte) uint32 {
	a, b := uint32(1), uint32(0)
	for _, v := range p {
		a = (a + uint32(v)) % 65521
		b = (b + a) % 65521
	}
	return b<<16 | a
}

func slowCRC[T ~uint32 | ~uint64](p []byte, poly T) T {
	c := ^T(0)
	for _, v := range p {
		c ^= T(v)
		for i := 0; i < 8; i++ {
			if c&1 != 0 {
				c = c>>1 ^ poly
			} else {
				c >>= 1
			}
		}
	}
	return ^c
}

func TestAdler(t *testing.T) {
	for _, p := range [][]byte{nil, []byte("123456789"), bytes.Repeat([]byte{255}, 7000)} {
		if adler32.Checksum(p) != slowAdler(p) {
			t.Fatal("Adler mismatch")
		}
	}
	if adler32.Checksum([]byte("123456789")) != 0x091e01de {
		t.Fatal("reference vector")
	}
}

func TestCRC32(t *testing.T) {
	for _, poly := range []uint32{crc32.IEEE, crc32.Castagnoli, crc32.Koopman} {
		tab := crc32.MakeTable(poly)
		for _, p := range [][]byte{nil, []byte("123456789"), bytes.Repeat([]byte{0xa5}, 513)} {
			want := slowCRC(p, poly)
			if crc32.Checksum(p, tab) != want {
				t.Fatal("bitwise CRC32 mismatch")
			}
			for i := 0; i <= len(p); i++ {
				c := crc32.Update(0, tab, p[:i])
				if crc32.Update(c, tab, p[i:]) != want {
					t.Fatal("CRC32 chunk boundary")
				}
			}
			h := crc32.New(tab)
			h.Write(p)
			if h.Sum32() != want || binary.BigEndian.Uint32(h.Sum(nil)) != want {
				t.Fatal("CRC32 digest representation")
			}
		}
	}
	p := []byte("123456789")
	if crc32.ChecksumIEEE(p) != 0xcbf43926 || crc32.Checksum(p, crc32.MakeTable(crc32.Castagnoli)) != 0xe3069283 {
		t.Fatal("reference vectors")
	}
}

func TestCRC64(t *testing.T) {
	for _, poly := range []uint64{crc64.ISO, crc64.ECMA} {
		tab := crc64.MakeTable(poly)
		for _, p := range [][]byte{nil, []byte("123456789"), bytes.Repeat([]byte{0xa5}, 513)} {
			want := slowCRC(p, poly)
			if crc64.Checksum(p, tab) != want {
				t.Fatal("bitwise CRC64 mismatch")
			}
			for i := 0; i <= len(p); i++ {
				c := crc64.Update(0, tab, p[:i])
				if crc64.Update(c, tab, p[i:]) != want {
					t.Fatal("CRC64 chunk boundary")
				}
			}
			h := crc64.New(tab)
			h.Write(p)
			if h.Sum64() != want || binary.BigEndian.Uint64(h.Sum(nil)) != want {
				t.Fatal("CRC64 digest representation")
			}
		}
	}
	p := []byte("123456789")
	if crc64.Checksum(p, crc64.MakeTable(crc64.ISO)) != 0xb90956c775a41001 || crc64.Checksum(p, crc64.MakeTable(crc64.ECMA)) != 0x995dc9bbdf1939fa {
		t.Fatal("reference vectors")
	}
}

func TestResumeAndReject(t *testing.T) {
	pairs := [][2]hash.Hash{
		{crc32.NewIEEE(), crc32.New(crc32.MakeTable(crc32.Castagnoli))},
		{crc64.New(crc64.MakeTable(crc64.ISO)), crc64.New(crc64.MakeTable(crc64.ECMA))},
	}
	for _, pair := range pairs {
		h, other := pair[0], pair[1]
		h.Write([]byte("prefix"))
		state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		other.Write([]byte("other"))
		before := other.Sum(nil)
		if other.(encoding.BinaryUnmarshaler).UnmarshalBinary(state) == nil || !bytes.Equal(other.Sum(nil), before) {
			t.Fatal("wrong table rejection or receiver change")
		}
		before = h.Sum(nil)
		if h.(encoding.BinaryUnmarshaler).UnmarshalBinary(state[:len(state)-1]) == nil || !bytes.Equal(h.Sum(nil), before) {
			t.Fatal("truncated state rejection or receiver change")
		}
		h.Write([]byte("suffix"))
		want := h.Sum(nil)
		h.Reset()
		if err := h.(encoding.BinaryUnmarshaler).UnmarshalBinary(state); err != nil {
			t.Fatal(err)
		}
		h.Write([]byte("suffix"))
		if !bytes.Equal(h.Sum(nil), want) {
			t.Fatal("resume")
		}
	}
}

func TestAdlerState(t *testing.T) {
	h := adler32.New()
	h.Write([]byte("prefix"))
	state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	restored := adler32.New()
	if err := restored.(encoding.BinaryUnmarshaler).UnmarshalBinary(state); err != nil {
		t.Fatal(err)
	}
	restored.Write([]byte("suffix"))
	want := slowAdler([]byte("prefixsuffix"))
	if restored.Sum32() != want || binary.BigEndian.Uint32(restored.Sum(nil)) != want {
		t.Fatal("Adler state continuation")
	}
}
