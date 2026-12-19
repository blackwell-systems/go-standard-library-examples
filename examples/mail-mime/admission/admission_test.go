package admission

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
)

var errLimit = errors.New("message policy limit")
var errPolicy = errors.New("unsupported message representation")

// Fixed synthetic policy; all limits are trusted and small.
type limits struct {
	wire, leaf, total int64
	parts, depth      int
}
type record struct {
	media string
	data  []byte
}
type staging struct {
	lim       limits
	parts     int
	remaining int64
	records   []record
}

func bounded(r io.Reader, max int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, errLimit
	}
	return b, nil
}

// tag::admission[]
func admit(r io.Reader, lim limits) ([]record, error) {
	raw, err := bounded(r, lim.wire)
	if err != nil {
		return nil, err
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if !hasBlankLine(raw) {
		return nil, io.ErrUnexpectedEOF
	}
	s := staging{lim: lim, remaining: lim.total}
	if err := s.visit(msg.Header, msg.Body, 0); err != nil {
		return nil, err
	}
	if len(s.records) == 0 {
		return nil, errPolicy
	}
	return s.records, nil
}

// end::admission[]

// hasBlankLine reports whether the header block of a parsed message was
// terminated. ReadMessage also accepts input that ends before that line.
func hasBlankLine(raw []byte) bool {
	return bytes.Contains(raw, []byte("\n\r\n")) ||
		bytes.Contains(raw, []byte("\n\n"))
}

func one(h map[string][]string, key string, required bool) (string, error) {
	vs := h[key]
	if len(vs) == 0 && !required {
		return "", nil
	}
	if len(vs) != 1 || strings.TrimSpace(vs[0]) == "" {
		return "", errPolicy
	}
	return vs[0], nil
}

func (s *staging) visit(h map[string][]string, body io.Reader, depth int) error {
	if depth > s.lim.depth || s.parts >= s.lim.parts {
		return errLimit
	}
	s.parts++ // root, containers and leaves all consume a node
	typ, err := one(h, "Content-Type", true)
	if err != nil {
		return err
	}
	media, params, err := mime.ParseMediaType(typ)
	if err != nil {
		return err
	}
	coding, err := one(h, "Content-Transfer-Encoding", false)
	if err != nil {
		return err
	}
	coding = strings.ToLower(strings.TrimSpace(coding))
	// Consume the full current entity before decoding or descending.
	// A missing enclosing delimiter must not disappear behind a codec.
	raw, err := bounded(body, s.lim.wire)
	if err != nil {
		return err
	}
	switch media {
	case "multipart/mixed":
		if coding != "" && coding != "binary" {
			return errPolicy
		}
		boundary := params["boundary"]
		if boundary == "" {
			return errPolicy
		}
		return s.children(raw, boundary, depth)
	case "text/plain", "application/octet-stream":
		return s.leaf(raw, media, coding)
	default:
		return errPolicy
	}
}

// tag::children[]
func (s *staging) children(
	raw []byte, boundary string, depth int,
) error {
	r := multipart.NewReader(bytes.NewReader(raw), boundary)
	for {
		part, err := r.NextRawPart()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := s.visit(part.Header, part, depth+1); err != nil {
			return err
		}
	}
}

// end::children[]

func (s *staging) leaf(raw []byte, media, coding string) error {
	max := min(s.lim.leaf, s.remaining)
	var data []byte
	var err error
	switch coding {
	case "", "binary":
		data = raw
	case "base64":
		// Complete-input decoding; allocation bounded by the wire ceiling.
		data, err = base64.StdEncoding.Strict().DecodeString(string(raw))
	case "quoted-printable":
		data, err = bounded(quotedprintable.NewReader(bytes.NewReader(raw)), max)
	default:
		return errPolicy
	}
	if err != nil {
		return err
	}
	if int64(len(data)) > max {
		return errLimit
	}
	s.remaining -= int64(len(data))
	s.records = append(s.records, record{media, data})
	return nil
}

func entity(media, coding, body string) string {
	h := "Content-Type: " + media + "\r\n"
	if coding != "" {
		h += "Content-Transfer-Encoding: " + coding + "\r\n"
	}
	return h + "\r\n" + body
}
func mixed(boundary string, children ...string) string {
	var b strings.Builder
	for _, child := range children {
		fmt.Fprintf(&b, "--%s\r\n%s\r\n", boundary, child)
	}
	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return entity("multipart/mixed; boundary="+boundary, "", b.String())
}
func sample() string {
	return mixed("outer", entity("text/plain", "quoted-printable", "oak=20leaf"),
		mixed("inner", entity("application/octet-stream", "base64", "AAEC")))
}
func policy() limits { return limits{wire: 4096, leaf: 8, total: 11, parts: 4, depth: 2} }

func TestExactAdmission(t *testing.T) {
	msg := sample()
	lim := policy()
	lim.wire = int64(len(msg))
	got, err := admit(strings.NewReader(msg), lim)
	if err != nil || len(got) != 2 {
		t.Fatalf("records=%v err=%v", got, err)
	}
	if got[0].media != "text/plain" || string(got[0].data) != "oak leaf" ||
		got[1].media != "application/octet-stream" || !bytes.Equal(got[1].data, []byte{0, 1, 2}) {
		t.Fatalf("wrong records: %v", got)
	}
}
func TestIndependentLimits(t *testing.T) {
	msg := sample()
	cases := []struct {
		name   string
		change func(*limits)
	}{
		{"wire", func(l *limits) { l.wire = int64(len(msg)) - 1 }},
		{"leaf", func(l *limits) { l.leaf-- }},
		{"aggregate", func(l *limits) { l.total-- }},
		{"nodes", func(l *limits) { l.parts-- }},
		{"depth", func(l *limits) { l.depth-- }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lim := policy()
			tc.change(&lim)
			got, err := admit(strings.NewReader(msg), lim)
			if got != nil || !errors.Is(err, errLimit) {
				t.Fatalf("records=%v err=%v", got, err)
			}
		})
	}
}
func TestRejectedRepresentations(t *testing.T) {
	good := entity("text/plain", "", "oak")
	cases := []struct{ name, bad string }{
		{"unsupported-coding", entity("text/plain", "x-custom", "leaf")},
		{"bad-base64-after-prefix", entity("application/octet-stream", "base64", "AAEC!")},
		{"bad-base64-after-padding", entity("application/octet-stream", "base64", "YQ==Yg==")},
		{"bad-qp-after-prefix", entity("text/plain", "quoted-printable", "leaf\x00")},
		{"partial-media-type", entity("text/plain; broken", "", "leaf")},
		{"duplicate-type", "Content-Type: text/plain\r\ncontent-type: text/plain\r\n\r\nleaf"},
		{"duplicate-coding", "Content-Type: text/plain\r\nContent-Transfer-Encoding: binary\r\nContent-Transfer-Encoding: base64\r\n\r\nleaf"},
		{"unsupported-type", entity("text/html", "", "leaf")},
		{"missing-type", "Subject: leaf\r\n\r\nleaf"},
		{"encoded-container", entity("multipart/mixed; boundary=x", "base64", "eA==")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := admit(strings.NewReader(mixed("outer", good, tc.bad)), policy())
			if got != nil || err == nil {
				t.Fatalf("records=%v err=%v", got, err)
			}
		})
	}
}
func TestIncompleteRootHeader(t *testing.T) {
	for _, wire := range []string{
		"Content-Type: text/plain",
		"Content-Type: text/plain\r\n",
	} {
		got, err := admit(strings.NewReader(wire), policy())
		if got != nil || err != io.ErrUnexpectedEOF {
			t.Errorf("%q: records=%v err=%v", wire, got, err)
		}
	}
	for _, wire := range []string{
		"Content-Type: text/plain\r\n\r\n",
		"Content-Type: text/plain\n\n",
	} {
		got, err := admit(strings.NewReader(wire), policy())
		if len(got) != 1 || len(got[0].data) != 0 || err != nil {
			t.Errorf("%q: records=%v err=%v", wire, got, err)
		}
	}
}

func TestMissingDelimiters(t *testing.T) {
	msg := sample()
	for _, boundary := range []string{"inner", "outer"} {
		t.Run(boundary, func(t *testing.T) {
			bad := strings.Replace(msg, "--"+boundary+"--\r\n", "", 1)
			got, err := admit(strings.NewReader(bad), policy())
			if got != nil || err == nil {
				t.Fatalf("records=%v err=%v", got, err)
			}
		})
	}
}
func TestEpilogueCountsAgainstWire(t *testing.T) {
	msg := sample()
	lim := policy()
	lim.wire = int64(len(msg))
	got, err := admit(strings.NewReader(msg+"ignored epilogue"), lim)
	if got != nil || !errors.Is(err, errLimit) {
		t.Fatalf("records=%v err=%v", got, err)
	}
}

type terminalReader struct {
	data string
	err  error
}

func (r *terminalReader) Read(p []byte) (int, error) {
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		return n, r.err
	}
	return n, nil
}
func TestTerminalReadError(t *testing.T) {
	sentinel := errors.New("input failed")
	got, err := admit(&terminalReader{sample(), sentinel}, policy())
	if got != nil || !errors.Is(err, sentinel) {
		t.Fatalf("records=%v err=%v", got, err)
	}
}
