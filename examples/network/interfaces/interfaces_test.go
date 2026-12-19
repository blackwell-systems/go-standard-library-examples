package interfaces

import (
	"bytes"
	"errors"
	"net"
	"testing"
)

func TestInterfaceInvalidSelectors(t *testing.T) {
	for _, lookup := range []func() (*net.Interface, error){
		func() (*net.Interface, error) { return net.InterfaceByIndex(0) },
		func() (*net.Interface, error) { return net.InterfaceByName("") },
	} {
		got, err := lookup()
		var op *net.OpError
		if got != nil || !errors.As(err, &op) || op.Op != "route" {
			t.Fatal("unexpected interface lookup outcome", err)
		}
	}
	var absent *net.Interface
	for _, query := range []func() ([]net.Addr, error){absent.Addrs, absent.MulticastAddrs} {
		got, err := query()
		var op *net.OpError
		if got != nil || !errors.As(err, &op) || op.Op != "route" {
			t.Fatal("unexpected absent interface outcome", err)
		}
	}
}

// tag::hardware[]
func hardwareKey(raw string) (string, error) {
	addr, err := net.ParseMAC(raw)
	if err != nil {
		return "", err
	}
	return addr.String(), nil
}

// end::hardware[]

func TestHardwareAndFlags(t *testing.T) {
	a, err := net.ParseMAC("02:00:00:00:00:01")
	if err != nil {
		t.Fatal(err)
	}
	b, err := net.ParseMAC("02-00-00-00-00-01")
	if err != nil || !bytes.Equal(a, b) {
		t.Fatal("representation", err)
	}
	got, err := hardwareKey("02-00-00-00-00-01")
	if err != nil || got != "02:00:00:00:00:01" {
		t.Fatal(got, err)
	}
	if _, err = hardwareKey("not-a-hardware-address"); err == nil {
		t.Fatal("invalid accepted")
	}
	extended, err := net.ParseMAC("02:00:00:00:00:00:00:01")
	if err != nil || len(extended) != 8 {
		t.Fatal("EUI-64", err)
	}
	flags := net.FlagUp | net.FlagLoopback
	if flags&net.FlagUp == 0 || flags&net.FlagLoopback == 0 || flags&net.FlagMulticast != 0 {
		t.Fatal("flag mask")
	}
}

func TestInterfaceSnapshot(t *testing.T) {
	// Observational only; no host names, addresses, counts or MACs in output.
	all, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = net.InterfaceAddrs(); err != nil {
		t.Fatal(err)
	}
	for _, i := range all {
		if i.Index <= 0 || i.Name == "" {
			t.Fatal("invalid interface selector")
		}
	}
	// Do not assert cross-call identity: interfaces can change between calls.
}
