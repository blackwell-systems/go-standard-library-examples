package slogcontract

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"testing"
	"testing/slogtest"
)

// tag::records[]
func records(t *testing.T, b *bytes.Buffer) []map[string]any {
	t.Helper()
	d := json.NewDecoder(b)
	var out []map[string]any
	for {
		var m map[string]any
		err := d.Decode(&m)
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
}

// end::records[]

// tag::handler-contract[]
func TestHandlerContract(t *testing.T) {
	var b bytes.Buffer
	h := slog.NewJSONHandler(&b, nil)
	err := slogtest.TestHandler(h, func() []map[string]any {
		return records(t, bytes.NewBuffer(b.Bytes()))
	})
	if err != nil {
		t.Fatal(err)
	}
}

// end::handler-contract[]

func TestMissingLevel(t *testing.T) {
	var b bytes.Buffer
	h := slog.NewJSONHandler(&b, nil)
	err := slogtest.TestHandler(h, func() []map[string]any {
		out := records(t, bytes.NewBuffer(b.Bytes()))
		for _, m := range out {
			delete(m, slog.LevelKey)
		}
		return out
	})
	if err == nil {
		t.Fatal("missing level not detected")
	}
}

// tag::handler-subtests[]
func TestHandlerSubtests(t *testing.T) {
	var b bytes.Buffer
	slogtest.Run(t, func(t *testing.T) slog.Handler {
		b.Reset()
		return slog.NewJSONHandler(&b, nil)
	}, func(t *testing.T) map[string]any {
		out := records(t, &b)
		if len(out) != 1 {
			t.Fatalf("records: %d", len(out))
		}
		return out[0]
	})
}

// end::handler-subtests[]
