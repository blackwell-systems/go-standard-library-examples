package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type requestKey struct{}

// tag::context-wrapper[]
type observing struct {
	next     slog.Handler
	failures *atomic.Int32
}

func (h observing) Enabled(ctx context.Context, l slog.Level) bool {
	return h.next.Enabled(ctx, l)
}
func (h observing) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(requestKey{}).(string); ok {
		r = r.Clone()
		r.AddAttrs(slog.String("request_id", id))
	}
	err := h.next.Handle(ctx, r)
	if err != nil {
		h.failures.Add(1)
	}
	return err
}
func (h observing) WithAttrs(a []slog.Attr) slog.Handler {
	return observing{h.next.WithAttrs(a), h.failures}
}
func (h observing) WithGroup(name string) slog.Handler {
	return observing{h.next.WithGroup(name), h.failures}
}

// end::context-wrapper[]

func TestDerivedContext(t *testing.T) {
	var b bytes.Buffer
	var failures atomic.Int32
	root := slog.New(observing{slog.NewJSONHandler(&b, nil), &failures})
	child := root.With("service", "records").WithGroup("job").With("kind", "import")
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), requestKey{}, "oak"))
	cancel()
	child.InfoContext(ctx, "child", "count", 2)
	root.Info("root")
	dec := json.NewDecoder(&b)
	var first, second map[string]any
	if err := dec.Decode(&first); err != nil {
		t.Fatal(err)
	}
	if err := dec.Decode(&second); err != nil {
		t.Fatal(err)
	}
	job, ok := first["job"].(map[string]any)
	if !ok || first["service"] != "records" || job["kind"] != "import" || job["count"] != float64(2) || job["request_id"] != "oak" {
		t.Fatal(first)
	}
	for _, k := range []string{"service", "job", "request_id"} {
		if _, ok := second[k]; ok {
			t.Fatalf("parent inherited %s: %v", k, second)
		}
	}
	if second["msg"] != "root" || failures.Load() != 0 {
		t.Fatal(second, failures.Load())
	}
}

var errSink = errors.New("synthetic sink failure")

type failSink struct{ calls atomic.Int32 }

func (w *failSink) Write([]byte) (int, error) { w.calls.Add(1); return 0, errSink }
func TestDerivedFailureObservation(t *testing.T) {
	var w failSink
	var failures atomic.Int32
	root := slog.New(observing{slog.NewJSONHandler(&w, nil), &failures})
	child := root.WithGroup("job").With("kind", "import")
	child.Debug("filtered")
	child.Info("accepted")
	if w.calls.Load() != 1 || failures.Load() != 1 {
		t.Fatal(w.calls.Load(), failures.Load())
	}
	r := slog.NewRecord(time.Time{}, slog.LevelInfo, "direct", 0)
	if err := child.Handler().Handle(context.Background(), r); !errors.Is(err, errSink) {
		t.Fatal(err)
	}
	if w.calls.Load() != 2 || failures.Load() != 2 {
		t.Fatal(w.calls.Load(), failures.Load())
	}
}

func TestDerivedConcurrentOutput(t *testing.T) {
	var b bytes.Buffer
	var failures atomic.Int32
	root := slog.New(observing{slog.NewJSONHandler(&b, nil), &failures})
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func(i int) { defer wg.Done(); root.With("worker", i).WithGroup("job").Info("event", "count", i) }(i)
	}
	wg.Wait()
	seen := map[int]bool{}
	dec := json.NewDecoder(&b)
	for dec.More() {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatal(err)
		}
		worker, ok := m["worker"].(float64)
		job, ok2 := m["job"].(map[string]any)
		if !ok || !ok2 || job["count"] != worker || worker < 0 || worker >= 24 || seen[int(worker)] {
			t.Fatal(m)
		}
		seen[int(worker)] = true
	}
	if len(seen) != 24 || failures.Load() != 0 {
		t.Fatal(seen, failures.Load())
	}
}

func TestCloneAndPayloadOwnership(t *testing.T) {
	r := slog.NewRecord(time.Time{}, slog.LevelInfo, "event", 0)
	payload := map[string]string{"state": "before"}
	r.AddAttrs(slog.Any("payload", payload))
	for i := 0; i < 12; i++ {
		r.AddAttrs(slog.Int("n", i))
	}
	// tag::clone-record[]
	copy := r.Clone()
	copy.AddAttrs(slog.String("child", "elm"))
	r.AddAttrs(slog.String("parent", "oak"))
	payload["state"] = "after"
	// end::clone-record[]
	check := func(rec slog.Record, want, absent string) {
		t.Helper()
		keys := map[string]bool{}
		rec.Attrs(func(a slog.Attr) bool {
			keys[a.Key] = true
			if a.Key == "payload" && a.Value.Any().(map[string]string)["state"] != "after" {
				t.Fatal(a)
			}
			return true
		})
		if rec.NumAttrs() != 14 || !keys[want] || keys[absent] || keys["!BUG"] {
			t.Fatal(keys, rec.NumAttrs())
		}
	}
	check(r, "parent", "child")
	check(copy, "child", "parent")
	calls := 0
	copy.Attrs(func(slog.Attr) bool { calls++; return false })
	if calls != 1 {
		t.Fatal(calls)
	}
}

type cycle struct{}

func (cycle) LogValue() slog.Value { return slog.AnyValue(cycle{}) }

type broken struct{}

func (broken) LogValue() slog.Value { panic("synthetic") }

type grouped struct{}

func (grouped) LogValue() slog.Value { return slog.GroupValue(slog.Any("inner", cycle{})) }
func TestResolveBoundary(t *testing.T) {
	for _, v := range []any{cycle{}, broken{}} {
		resolved := slog.AnyValue(v).Resolve()
		if resolved.Kind() == slog.KindLogValuer {
			t.Fatal(resolved)
		}
		if _, ok := resolved.Any().(error); !ok {
			t.Fatalf("resolved=%v", resolved)
		}
	}
	g := slog.AnyValue(grouped{}).Resolve()
	if g.Kind() != slog.KindGroup || len(g.Group()) != 1 || g.Group()[0].Value.Kind() != slog.KindLogValuer {
		t.Fatal(g)
	}
}

func TestLegacyBridge(t *testing.T) {
	var b bytes.Buffer
	h := slog.NewJSONHandler(&b, &slog.HandlerOptions{Level: slog.LevelWarn})
	// tag::legacy-bridge[]
	low := slog.NewLogLogger(h, slog.LevelInfo)
	high := slog.NewLogLogger(h, slog.LevelWarn)
	low.Print("filtered")
	high.Print("legacy")
	// end::legacy-bridge[]
	var m map[string]any
	if err := json.Unmarshal(b.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m["msg"] != "legacy" || m["level"] != "WARN" || strings.Contains(b.String(), "filtered") {
		t.Fatal(m)
	}
}
