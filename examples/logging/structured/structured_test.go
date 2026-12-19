package structured

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func noTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func records(t *testing.T, b *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

func TestJSONRepresentation(t *testing.T) {
	var b bytes.Buffer
	l := slog.New(slog.NewJSONHandler(&b, &slog.HandlerOptions{ReplaceAttr: noTime}))
	l.LogAttrs(context.Background(), slog.LevelInfo, "stored",
		slog.String("record", "oak"),
		slog.Int("count", 2),
		slog.Duration("elapsed", 3*time.Millisecond),
		slog.Bool("accepted", true))
	got := records(t, &b)
	if len(got) != 1 {
		t.Fatalf("records=%v", got)
	}
	m := got[0]
	if m["msg"] != "stored" || m["level"] != "INFO" || m["record"] != "oak" || m["count"] != float64(2) || m["elapsed"] != float64(3000000) || m["accepted"] != true {
		t.Fatalf("record=%v", m)
	}
	if _, ok := m["time"]; ok {
		t.Fatal("time not removed")
	}
	b.Reset()
	args := []any{"orphan"} // deliberately malformed input to exercise the runtime
	l.Info("unpaired", args...)
	got = records(t, &b)
	if len(got) != 1 || got[0]["!BADKEY"] != "orphan" {
		t.Fatalf("malformed args=%v", got)
	}
}

type lazy struct{ calls *atomic.Int32 }

func (v lazy) LogValue() slog.Value {
	v.calls.Add(1)
	return slog.StringValue("resolved")
}

func TestThresholdAndEvaluation(t *testing.T) {
	var b bytes.Buffer
	var level slog.LevelVar
	l := slog.New(slog.NewJSONHandler(&b, &slog.HandlerOptions{Level: &level, ReplaceAttr: noTime}))
	var eager, resolved atomic.Int32
	compute := func() string {
		eager.Add(1)
		return "computed"
	}
	l.Debug("hidden", "eager", compute(), "lazy", lazy{&resolved})
	if l.Enabled(context.Background(), slog.LevelDebug) {
		l.Debug("guarded", "eager", compute())
	}
	level.Set(slog.LevelDebug)
	l.Debug("visible", "lazy", lazy{&resolved})
	got := records(t, &b)
	if eager.Load() != 1 || resolved.Load() != 1 || len(got) != 1 || got[0]["msg"] != "visible" || got[0]["lazy"] != "resolved" {
		t.Fatalf("eager=%d resolved=%d records=%v", eager.Load(), resolved.Load(), got)
	}
}

var errWrite = errors.New("synthetic write failure")

type failing struct{ calls int }

func (w *failing) Write(p []byte) (int, error) {
	w.calls++
	return 0, errWrite
}

func TestHandlerErrorVisibility(t *testing.T) {
	var w failing
	h := slog.NewJSONHandler(&w, nil)
	ctx := context.Background()
	r := slog.NewRecord(time.Time{}, slog.LevelInfo, "event", 0)
	if err := h.Handle(ctx, r); !errors.Is(err, errWrite) {
		t.Fatalf("Handle error: %v", err)
	}
	slog.New(h).Info("event") // Logger has no error result
	if w.calls != 2 {
		t.Fatal(w.calls)
	}
}
