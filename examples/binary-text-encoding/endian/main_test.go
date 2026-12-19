package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

func TestInterpretation(t *testing.T) {
	for _, tc := range []struct {
		b uint8
		s int8
	}{
		{0, 0}, {0x7F, 127}, {0x80, -128}, {0xB6, -74}, {0xFF, -1},
	} {
		u, s := interpretations(tc.b)
		if u != tc.b || s != tc.s {
			t.Fatal(u, s)
		}
	}
}

func TestOrders(t *testing.T) {
	big, little := orders(0x01020304)
	if big != [4]byte{1, 2, 3, 4} || little != [4]byte{4, 3, 2, 1} {
		t.Fatal(big, little)
	}
	for _, order := range []binary.ByteOrder{
		binary.BigEndian, binary.LittleEndian, binary.NativeEndian,
	} {
		b := make([]byte, 9)
		b[8] = 0xA5
		order.PutUint64(b, 0x0102030405060708)
		if order.Uint64(b) != 0x0102030405060708 || b[8] != 0xA5 {
			t.Fatal(order, b)
		}
		order.PutUint32(b, 0x01020304)
		if order.Uint32(b) != 0x01020304 {
			t.Fatal(order, b)
		}
		order.PutUint16(b, 0x0102)
		if order.Uint16(b) != 0x0102 {
			t.Fatal(order, b)
		}
	}
}

func TestShortBufferPanics(t *testing.T) {
	for _, order := range []binary.ByteOrder{
		binary.BigEndian, binary.LittleEndian, binary.NativeEndian,
	} {
		for _, op := range []func(){
			func() { order.Uint16(make([]byte, 1)) },
			func() { order.Uint32(make([]byte, 3)) },
			func() { order.Uint64(make([]byte, 7)) },
			func() { order.PutUint16(make([]byte, 1), 1) },
			func() { order.PutUint32(make([]byte, 3), 1) },
			func() { order.PutUint64(make([]byte, 7), 1) },
		} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("%s: expected short buffer panic", order)
					}
				}()
				op()
			}()
		}
	}
}

func TestAppendField(t *testing.T) {
	for _, capacity := range []int{1, 8} {
		dst := make([]byte, 1, capacity)
		dst[0] = 0xA5
		got := appendField(dst, 0x1234)
		if !bytes.Equal(got, []byte{0xA5, 0x12, 0x34}) ||
			len(dst) != 1 || dst[0] != 0xA5 {
			t.Fatal(got, dst)
		}
	}
	for _, order := range []binary.AppendByteOrder{
		binary.BigEndian, binary.LittleEndian, binary.NativeEndian,
	} {
		got := order.AppendUint16([]byte{0xA5}, 0x0102)
		got = order.AppendUint32(got, 0x01020304)
		got = order.AppendUint64(got, 0x0102030405060708)
		decoder := order.(binary.ByteOrder)
		if len(got) != 15 || got[0] != 0xA5 ||
			decoder.Uint16(got[1:]) != 0x0102 ||
			decoder.Uint32(got[3:]) != 0x01020304 ||
			decoder.Uint64(got[7:]) != 0x0102030405060708 {
			t.Fatal(order, got)
		}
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
