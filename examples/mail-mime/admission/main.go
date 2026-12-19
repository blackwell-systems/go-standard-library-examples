package main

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
	"os"
	"strings"
)

var errLimit = errors.New("message policy limit")
var errPolicy = errors.New("unsupported message representation")

// tag::types[]
// limits are small nonnegative values chosen by the program.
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

// end::types[]

// tag::bounded[]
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

// end::bounded[]

// tag::admission[]
// hasBlankLine reports whether raw has a line that ends a header.
func hasBlankLine(raw []byte) bool {
	return bytes.Contains(raw, []byte("\n\r\n")) ||
		bytes.Contains(raw, []byte("\n\n"))
}

func admit(r io.Reader, lim limits) ([]record, error) {
	raw, err := bounded(r, lim.wire)
	if err != nil {
		return nil, err
	}
	if !hasBlankLine(raw) {
		return nil, io.ErrUnexpectedEOF
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return nil, err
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

// one returns the only value of a field, however its name is spelled.
func one(h map[string][]string, name string) (string, error) {
	var values []string
	for key, vs := range h {
		if strings.EqualFold(strings.TrimSpace(key), name) {
			values = append(values, vs...)
		}
	}
	if len(values) == 0 {
		return "", nil
	}
	if len(values) > 1 || strings.TrimSpace(values[0]) == "" {
		return "", errPolicy
	}
	return values[0], nil
}

// tag::visit[]
func (s *staging) visit(
	h map[string][]string, body io.Reader, depth int,
) error {
	if depth > s.lim.depth || s.parts >= s.lim.parts {
		return errLimit
	}
	s.parts++
	raw, err := bounded(body, s.lim.wire)
	if err != nil {
		return err
	}
	typ, err := one(h, "Content-Type")
	if err != nil {
		return err
	}
	media, params, err := mime.ParseMediaType(typ)
	if err != nil {
		return err
	}
	coding, err := one(h, "Content-Transfer-Encoding")
	if err != nil {
		return err
	}
	coding = strings.ToLower(strings.TrimSpace(coding))
	return s.interpret(raw, media, coding, params["boundary"], depth)
}

// end::visit[]

func (s *staging) interpret(
	raw []byte, media, coding, boundary string, depth int,
) error {
	switch media {
	case "multipart/mixed":
		if boundary == "" || coding != "" && coding != "binary" {
			return errPolicy
		}
		return s.children(raw, boundary, depth)
	case "text/plain", "application/octet-stream":
		return s.leaf(raw, media, coding)
	}
	return errPolicy
}

// tag::closed[]
// closed reports whether raw has the line that ends the container.
func closed(raw []byte, boundary string) bool {
	for line := range bytes.Lines(raw) {
		line = bytes.TrimRight(line, " \t\r\n")
		if string(line) == "--"+boundary+"--" {
			return true
		}
	}
	return false
}

// end::closed[]

// tag::children[]
func (s *staging) children(
	raw []byte, boundary string, depth int,
) error {
	r := multipart.NewReader(bytes.NewReader(raw), boundary)
	for {
		part, err := r.NextRawPart()
		if err == io.EOF {
			if !closed(raw, boundary) {
				return io.ErrUnexpectedEOF
			}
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

func policy() limits {
	return limits{wire: 4096, leaf: 8, total: 11, parts: 4, depth: 2}
}

func run(w io.Writer) error {
	// tag::admission-use[]
	whole := sample()
	for _, c := range []struct{ name, text string }{
		{"whole", whole},
		{"no blank line", "Content-Type: text/plain\r\n"},
		{"cut in the second part's header",
			whole[:strings.Index(whole, "boundary=inner")]},
		{"no final delimiter",
			strings.TrimSuffix(whole, "--outer--\r\n")},
	} {
		records, err := admit(strings.NewReader(c.text), policy())
		fmt.Fprintf(w, "%s: %d records, err=%v\n",
			c.name, len(records), err)
		for _, r := range records {
			fmt.Fprintf(w, "  %s %q\n", r.media, r.data)
		}
	}
	// end::admission-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
