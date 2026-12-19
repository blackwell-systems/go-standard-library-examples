//go:build go1.26

package handlers

import (
	"context"
	"errors"
	"log/slog"
	"runtime"
	"strings"
	"testing"
	"time"
)

type probe struct {
	enabled   bool
	err       error
	appendKey string
	records   []slog.Record
	attrs     []slog.Attr
	mutate    bool
}

func (p *probe) Enabled(context.Context, slog.Level) bool { return p.enabled }
func (p *probe) Handle(_ context.Context, r slog.Record) error {
	r.AddAttrs(slog.String(p.appendKey, "added"))
	p.records = append(p.records, r)
	return p.err
}
func (p *probe) WithAttrs(a []slog.Attr) slog.Handler {
	p.attrs = a
	if p.mutate && len(a) > 0 {
		a[0] = slog.String("changed", "elm")
	}
	return p
}
func (p *probe) WithGroup(string) slog.Handler { return p }

func TestMultiHandlerDispatch(t *testing.T) {
	a := &probe{enabled: true, err: errors.New("first"), appendKey: "first"}
	b := &probe{enabled: true, err: errors.New("second"), appendKey: "second"}
	c := &probe{appendKey: "disabled"}
	h := slog.NewMultiHandler(a, b, c)
	ctx := context.Background()
	r := slog.NewRecord(time.Time{}, slog.LevelInfo, "event", 0)
	for i := 0; i < 12; i++ {
		r.AddAttrs(slog.Int("n", i))
	}
	// tag::multi-dispatch[]
	if !h.Enabled(ctx, r.Level) {
		t.Fatal("record unexpectedly disabled")
	}
	err := h.Handle(ctx, r)
	if !errors.Is(err, a.err) || !errors.Is(err, b.err) {
		t.Fatalf("joined errors: %v", err)
	}
	// end::multi-dispatch[]
	if len(a.records) != 1 || len(b.records) != 1 || len(c.records) != 0 || r.NumAttrs() != 12 {
		t.Fatal("dispatch count or original record")
	}
	for _, p := range []*probe{a, b} {
		keys := map[string]bool{}
		p.records[0].Attrs(func(a slog.Attr) bool { keys[a.Key] = true; return true })
		if p.records[0].NumAttrs() != 13 || !keys[p.appendKey] || keys["!BUG"] || (keys["first"] && keys["second"]) {
			t.Fatal(keys)
		}
	}
}

// This records a source-derived hypothesis, not a required API guarantee.
// Independent replay must distinguish the documented ownership contract
// from the observed implementation, and report a changed result separately.
func TestMultiHandlerAttrOwnershipObservation(t *testing.T) {
	a := &probe{mutate: true}
	b := &probe{}
	h := slog.NewMultiHandler(a, b)
	h.WithAttrs([]slog.Attr{slog.String("original", "oak")})
	if len(a.attrs) != 1 || len(b.attrs) != 1 {
		t.Fatal("missing derivation")
	}
	t.Logf("second child observed %s", b.attrs[0].Key)
	if b.attrs[0].Key != "changed" {
		t.Fatalf("source hypothesis not observed: %v", b.attrs)
	}
	a.attrs[0] = slog.String("later", "oak")
	if b.attrs[0].Key != "later" {
		t.Fatalf("retained slices independent: %v", b.attrs)
	}
}

func TestRecordSource(t *testing.T) {
	if s := slog.NewRecord(time.Time{}, slog.LevelInfo, "none", 0).Source(); s != nil {
		t.Fatal(s)
	}
	var pcs [1]uintptr
	if runtime.Callers(1, pcs[:]) != 1 {
		t.Fatal("no PC")
	}
	r := slog.NewRecord(time.Time{}, slog.LevelInfo, "event", pcs[0])
	s := r.Source()
	if s == nil || !strings.HasSuffix(s.Function, ".TestRecordSource") || !strings.HasSuffix(s.File, "native_go126_test.go") || s.Line <= 0 {
		t.Fatal(s)
	}
}
