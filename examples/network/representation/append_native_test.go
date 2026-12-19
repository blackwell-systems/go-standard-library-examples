//go:build go1.24

package representation

import (
	"bytes"
	"net/url"
	"testing"
)

func TestURLAppendBinary(t *testing.T) {
	u, err := url.Parse("https://api.example.test/a%2Fb?q=x+y")
	if err != nil {
		t.Fatal(err)
	}
	b, err := u.AppendBinary([]byte("prefix:"))
	if err != nil || !bytes.Equal(b, []byte("prefix:"+u.String())) {
		t.Fatal("append result", err)
	}
}
