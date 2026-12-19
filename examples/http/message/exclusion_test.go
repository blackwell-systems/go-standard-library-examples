package message

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
)

func TestWriteSubsetRequiresStoredKey(t *testing.T) {
	h := make(http.Header)
	h.Set("Authorization", "synthetic")
	var b bytes.Buffer
	if e := h.WriteSubset(&b, map[string]bool{"authorization": true}); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(b.String(), "Authorization: synthetic\r\n") {
		t.Fatal("noncanonical exclusion unexpectedly matched")
	}
	b.Reset()
	if e := h.WriteSubset(&b, map[string]bool{http.CanonicalHeaderKey("authorization"): true}); e != nil || b.Len() != 0 {
		t.Fatal(e, b.Len())
	}
}
