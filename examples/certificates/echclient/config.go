package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
)

func u16(b []byte, n int) []byte { return binary.BigEndian.AppendUint16(b, uint16(n)) }
func vector(b, v []byte) []byte  { return append(u16(b, len(v)), v...) }

// newKey creates an ECH key for publicName and the list that clients need.
// It covers only what this example needs: X25519, HKDF-SHA256, AES-128-GCM.
func newKey(id byte, publicName string) (tls.EncryptedClientHelloKey, []byte, error) {
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return tls.EncryptedClientHelloKey{}, nil, err
	}
	body := vector([]byte{id, 0, 0x20}, k.PublicKey().Bytes())
	body = vector(body, []byte{0, 1, 0, 1})
	body = append(body, 0, byte(len(publicName)))
	body = append(body, publicName...)
	body = u16(body, 0) // no extensions
	config := vector([]byte{0xfe, 0x0d}, body)
	key := tls.EncryptedClientHelloKey{
		Config:      config,
		PrivateKey:  k.Bytes(),
		SendAsRetry: true,
	}
	return key, vector(nil, config), nil
}
