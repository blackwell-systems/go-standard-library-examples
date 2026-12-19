//go:build go1.25

package multipartfixture

import (
	"mime"
	"mime/multipart"
	"testing"
)

func TestFileDisposition(t *testing.T) {
	name, filename := `tag"one`, `oak\".txt`
	value := multipart.FileContentDisposition(name, filename)
	typ, p, err := mime.ParseMediaType(value)
	if err != nil || typ != "form-data" || p["name"] != name || p["filename"] != filename {
		t.Fatal(value, typ, p, err)
	}
}
