package representation

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestMediaType(t *testing.T) {
	// tag::parse-media[]
	media, params, err := mime.ParseMediaType(
		` Text/Plain; Charset="UTF-8"; name="a;b"`)
	if err != nil || media != "text/plain" ||
		params["charset"] != "UTF-8" || params["name"] != "a;b" {
		t.Fatal(media, params, err)
	}
	// end::parse-media[]
	media, params, err = mime.ParseMediaType(`text/plain; broken`)
	if media != "text/plain" || params != nil || !errors.Is(err, mime.ErrInvalidMediaParameter) {
		t.Fatal(media, params, err)
	}
	if _, _, err = mime.ParseMediaType(`text/plain; x=a; X=b`); err == nil {
		t.Fatal("conflicting parameter accepted")
	}
	original := map[string]string{"filename": "caf\u00e9.txt", "name": "a;b"}
	encoded := mime.FormatMediaType("attachment", original)
	media, params, err = mime.ParseMediaType(encoded)
	if err != nil || media != "attachment" || params["filename"] != original["filename"] || params["name"] != original["name"] {
		t.Fatal(encoded, media, params, err)
	}
}

func TestHeaderWords(t *testing.T) {
	d := new(mime.WordDecoder)
	for _, enc := range []mime.WordEncoder{mime.BEncoding, mime.QEncoding} {
		word := enc.Encode("UTF-8", "caf\u00e9")
		got, err := d.Decode(word)
		if err != nil || got != "caf\u00e9" {
			t.Fatal(word, got, err)
		}
	}
	got, err := d.DecodeHeader("label =?UTF-8?Q?caf=C3=A9?= \t=?UTF-8?Q?_menu?=")
	if err != nil || got != "label caf\u00e9 menu" {
		t.Fatal(got, err)
	}
	const malformed = "=?UTF-8?Q?=XX?="
	if _, err = d.Decode(malformed); err == nil {
		t.Fatal("invalid word accepted")
	}
	got, err = d.DecodeHeader(malformed)
	if err != nil || got != malformed {
		t.Fatal(got, err)
	}
}

func TestMailRepresentation(t *testing.T) {
	const message = "From: =?UTF-8?Q?caf=C3=A9?= <a@example.test>\r\n" +
		"To: b@example.test\r\nDate: Tue, 02 Jan 2024 03:04:05 +0000\r\n" +
		"X-Tag: first\r\nX-Tag: second\r\n" +
		"Content-Transfer-Encoding: quoted-printable\r\n\r\ncaf=C3=A9\r\n"
	msg, err := mail.ReadMessage(strings.NewReader(message))
	if err != nil {
		t.Fatal(err)
	}
	from, err := msg.Header.AddressList("From")
	if err != nil || len(from) != 1 || from[0].Name != "caf\u00e9" || from[0].Address != "a@example.test" {
		t.Fatal(from, err)
	}
	if msg.Header.Get("x-tag") != "first" || len(msg.Header["X-Tag"]) != 2 {
		t.Fatal(msg.Header)
	}
	date, err := msg.Header.Date()
	if err != nil || !date.Equal(time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Fatal(date, err)
	}
	if _, err = msg.Header.AddressList("Cc"); !errors.Is(err, mail.ErrHeaderNotPresent) {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(msg.Body)
	if err != nil || string(raw) != "caf=C3=A9\r\n" {
		t.Fatal(string(raw), err)
	}
	decoded, err := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(raw)))
	if err != nil || string(decoded) != "caf\u00e9\r\n" {
		t.Fatal(string(decoded), err)
	}
}

func TestQuotedPrintableBinary(t *testing.T) {
	// tag::qp-binary[]
	var b bytes.Buffer
	w := quotedprintable.NewWriter(&b)
	w.Binary = true
	want := []byte{0, '=', '\n', '\r', 255, ' '}
	if n, err := w.Write(want); err != nil || n != len(want) {
		t.Fatal(n, err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(quotedprintable.NewReader(&b))
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal(got, err)
	}
	// end::qp-binary[]
}
