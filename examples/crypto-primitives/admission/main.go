package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
)

var errSize = errors.New("message too large")
var errMAC = errors.New("authentication failed")

// tag::admit[]
func admit(r io.Reader, key, tag []byte, limit int64) ([]byte, error) {
	if limit < 0 || limit > 1<<20 {
		return nil, errSize
	}
	mac := hmac.New(sha256.New, key)
	var stage bytes.Buffer
	n, err := io.Copy(io.MultiWriter(&stage, mac),
		io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if n > limit {
		return nil, errSize
	}
	if !hmac.Equal(mac.Sum(nil), tag) {
		return nil, errMAC
	}
	return stage.Bytes(), nil
}

// end::admit[]

func tagFor(key, p []byte) []byte { m := hmac.New(sha256.New, key); m.Write(p); return m.Sum(nil) }
func main() {
	// A fixed synthetic key is used only for this local contract fixture.
	key := []byte("test-only key; never a real credential")
	msg := []byte("record")
	out, err := admit(bytes.NewReader(msg), key, tagFor(key, msg), 6)
	fmt.Println("complete accepted:", err == nil && bytes.Equal(out, msg))
	_, err = admit(bytes.NewReader(msg), key, tagFor(key, msg), 5)
	fmt.Println("oversize rejected:", errors.Is(err, errSize))
	_, err = admit(bytes.NewReader(msg), key, tagFor(key, []byte("other")), 6)
	fmt.Println("wrong tag rejected:", errors.Is(err, errMAC))
}
