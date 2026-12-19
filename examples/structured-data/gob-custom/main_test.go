package main

import (
	"bytes"
	"encoding/gob"
	"errors"
	"os"
	"os/exec"
	"testing"
)

func TestDiscardPreservesTypeState(t *testing.T) {
	var b bytes.Buffer
	e := gob.NewEncoder(&b)
	for _, v := range []reading{7, 9} {
		if err := e.Encode(envelope{Value: v}); err != nil {
			t.Fatal(err)
		}
	}
	d := gob.NewDecoder(&b)
	var discard any
	if err := d.Decode(discard); err != nil {
		t.Fatal(err)
	}
	var out envelope
	if err := d.Decode(&out); err != nil || out.Value != reading(9) {
		t.Fatal(out, err)
	}
}

type badVersion struct{}

func (badVersion) GobEncode() ([]byte, error) {
	return []byte{2, 42}, nil
}

func TestVersionAndRange(t *testing.T) {
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(badVersion{}); err != nil {
		t.Fatal(err)
	}
	v := reading(7)
	if err := gob.NewDecoder(&b).Decode(&v); err == nil || v != 7 {
		t.Fatal(v, err)
	}
	for _, data := range [][]byte{{1}, {1, 101}, {2, 42}} {
		if err := v.GobDecode(data); err == nil || v != 7 {
			t.Fatal(v, err)
		}
	}
	if err := gob.NewEncoder(&b).Encode(reading(101)); err == nil {
		t.Fatal("accepted out-of-range reading")
	}
}

type both reading

func (v both) GobEncode() ([]byte, error) {
	return reading(v).GobEncode()
}

func (v *both) GobDecode(b []byte) error {
	return (*reading)(v).GobDecode(b)
}

func (both) MarshalBinary() ([]byte, error) {
	return nil, errors.New("unexpected binary encoder")
}

func (*both) UnmarshalBinary([]byte) error {
	return errors.New("unexpected binary decoder")
}

type binaryOnly uint8

func (v binaryOnly) MarshalBinary() ([]byte, error) {
	return []byte{byte(v)}, nil
}

func (v *binaryOnly) UnmarshalBinary(b []byte) error {
	if len(b) != 1 {
		return errors.New("bad binary length")
	}
	*v = binaryOnly(b[0])
	return nil
}

type textOnly int

func (textOnly) MarshalText() ([]byte, error) {
	return nil, errors.New("unexpected text encoder")
}

func (*textOnly) UnmarshalText([]byte) error {
	return errors.New("unexpected text decoder")
}

func TestDispatch(t *testing.T) {
	var b bytes.Buffer
	e := gob.NewEncoder(&b)
	for _, v := range []any{both(42), binaryOnly(7), textOnly(9)} {
		if err := e.Encode(v); err != nil {
			t.Fatal(err)
		}
	}
	d := gob.NewDecoder(&b)
	var a both
	var n binaryOnly
	var s textOnly
	for _, dst := range []any{&a, &n, &s} {
		if err := d.Decode(dst); err != nil {
			t.Fatal(err)
		}
	}
	if a != 42 || n != 7 || s != 9 {
		t.Fatal(a, n, s)
	}
}

func TestCustomMismatch(t *testing.T) {
	for _, tc := range []struct{ src, dst any }{
		{reading(7), new(uint8)},
		{uint8(7), new(reading)},
	} {
		var b bytes.Buffer
		if err := gob.NewEncoder(&b).Encode(tc.src); err != nil {
			t.Fatal(err)
		}
		if err := gob.NewDecoder(&b).Decode(tc.dst); err == nil {
			t.Fatal("accepted incompatible representation")
		}
	}
}

type conflictA int
type conflictB int

func TestRegistrationConflict(t *testing.T) {
	mode := os.Getenv("GOB_REGISTRATION_TEST")
	if mode != "" {
		defer func() {
			if recover() == nil {
				t.Error("registration did not panic")
			}
		}()
		gob.RegisterName("test/conflict/a", conflictA(0))
		switch mode {
		case "name":
			gob.RegisterName("test/conflict/a", conflictB(0))
		case "type":
			gob.RegisterName("test/conflict/b", conflictA(0))
		case "pointer":
			gob.RegisterName("test/conflict/b", new(conflictA))
		}
		return
	}
	for _, mode := range []string{"name", "type", "pointer"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRegistrationConflict$")
		cmd.Env = append(os.Environ(), "GOB_REGISTRATION_TEST="+mode)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(mode, string(b), err)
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

var observedDecodeErr = errors.New("custom decoder reached")

type observedReading struct {
	Called bool
}

func (v *observedReading) GobDecode(b []byte) error {
	v.Called = bytes.Equal(b, []byte{2, 42})
	return observedDecodeErr
}

func TestInvalidVersionDispatch(t *testing.T) {
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(badVersion{}); err != nil {
		t.Fatal(err)
	}
	var v observedReading
	err := gob.NewDecoder(&b).Decode(&v)
	if !errors.Is(err, observedDecodeErr) || !v.Called {
		t.Fatal(v, err)
	}
}
