package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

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
func TestTruncatedHeader(t *testing.T) {
	full := entity("text/plain", "", "")
	for _, msg := range []string{
		"Content-Type: text/plain\r\n",
		"Content-Type: text/plain",
		"Content-Type: text/plain\r\nSubject: leaf\r\n folded\r\n",
		"Content-Type: text/plain\n",
		"",
	} {
		got, err := admit(strings.NewReader(msg), policy())
		if got != nil || err == nil {
			t.Fatalf("%q: records=%v err=%v", msg, got, err)
		}
	}
	for _, msg := range []string{full, "Content-Type: text/plain\n\n"} {
		got, err := admit(strings.NewReader(msg), policy())
		if err != nil || len(got) != 1 || len(got[0].data) != 0 {
			t.Fatalf("%q: records=%v err=%v", msg, got, err)
		}
	}
}

// Every proper prefix of the sample that stops before the final
// delimiter is complete must be rejected.
func TestEveryPrefix(t *testing.T) {
	msg := sample()
	end := strings.Index(msg, "--outer--") + len("--outer--")
	for n := range end {
		if got, err := admit(strings.NewReader(msg[:n]), policy()); got != nil || err == nil {
			t.Fatalf("prefix %q: records=%v err=%v", msg[:n], got, err)
		}
	}
	for _, n := range []int{end, len(msg)} {
		if got, err := admit(strings.NewReader(msg[:n]), policy()); err != nil || len(got) != 2 {
			t.Fatalf("prefix %q: records=%v err=%v", msg[:n], got, err)
		}
	}
}

func TestSpacedFieldName(t *testing.T) {
	msg := "Content-Type: text/plain\r\nContent-Transfer-Encoding : base64\r\n\r\nb2Fr"
	got, err := admit(strings.NewReader(msg), policy())
	if err != nil || len(got) != 1 || string(got[0].data) != "oak" {
		t.Fatalf("records=%v err=%v", got, err)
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
