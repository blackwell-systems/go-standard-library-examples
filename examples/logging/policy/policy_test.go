package policy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestGlobalBridge(t *testing.T) {
	if os.Getenv("GOSL_BRIDGE_CHILD") == "1" {
		var before, after bytes.Buffer
		log.SetOutput(&before)
		log.SetFlags(0)
		log.SetPrefix("")
		// tag::bridge-global[]
		slog.Debug("hidden before")
		old := slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("visible before")
		slog.SetDefault(slog.New(slog.NewJSONHandler(&after,
			&slog.HandlerOptions{Level: slog.LevelWarn})))
		log.Print("hidden after")
		slog.SetLogLoggerLevel(slog.LevelWarn)
		log.Print("visible after")
		slog.Error("structured after")
		// end::bridge-global[]
		if old != slog.LevelInfo || strings.Contains(before.String(), "hidden") || !strings.Contains(before.String(), "visible before") {
			t.Fatalf("initial bridge: old=%v, out=%q", old, &before)
		}
		dec := json.NewDecoder(&after)
		for _, want := range [][2]string{{"WARN", "visible after"}, {"ERROR", "structured after"}} {
			var got map[string]any
			if err := dec.Decode(&got); err != nil || got["level"] != want[0] || got["msg"] != want[1] {
				t.Fatalf("record=%v, err=%v, want=%v", got, err, want)
			}
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			t.Fatalf("extra record: %v %v", extra, err)
		}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGlobalBridge$")
	cmd.Env = append(os.Environ(), "GOSL_BRIDGE_CHILD=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child: %v: %s", err, out)
	}
}

func TestLevelRepresentation(t *testing.T) {
	// tag::level-representation[]
	var level slog.Level
	if err := level.UnmarshalText([]byte("error-8")); err != nil {
		t.Fatal(err)
	}
	if level != slog.LevelInfo || level.String() != "INFO" {
		t.Fatalf("level=%v", level)
	}
	data, err := json.Marshal(slog.LevelInfo + 2)
	if err != nil || string(data) != `"INFO+2"` {
		t.Fatalf("data=%s err=%v", data, err)
	}
	// end::level-representation[]
	if err := json.Unmarshal(data, &level); err != nil || level != slog.LevelInfo+2 {
		t.Fatalf("roundtrip: %v %v", level, err)
	}
	var variable slog.LevelVar
	if err := variable.UnmarshalText([]byte("warn")); err != nil {
		t.Fatal(err)
	}
	if err := variable.UnmarshalText([]byte("unknown")); err == nil || variable.Level() != slog.LevelWarn {
		t.Fatalf("invalid update: %v %v", variable.Level(), err)
	}
	out, err := variable.MarshalText()
	if err != nil || string(out) != "WARN" || variable.String() != "LevelVar(WARN)" {
		t.Fatalf("representation: %s %v %v", out, variable.String(), err)
	}
}

func TestValueKinds(t *testing.T) {
	when := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
	attrs := []slog.Attr{slog.String("s", "oak"), slog.Int("i", 7), slog.Int64("i64", -2), slog.Uint64("u", 8), slog.Float64("f", 1.5), slog.Bool("b", true), slog.Time("t", when), slog.Duration("d", 3*time.Millisecond), slog.Any("nil", nil), slog.Group("g", slog.String("s", "oak"))}
	kinds := []slog.Kind{slog.KindString, slog.KindInt64, slog.KindInt64, slog.KindUint64, slog.KindFloat64, slog.KindBool, slog.KindTime, slog.KindDuration, slog.KindAny, slog.KindGroup}
	for i, attr := range attrs {
		if attr.Value.Kind() != kinds[i] {
			t.Fatalf("kind[%d]=%v", i, attr.Value.Kind())
		}
	}
	if attrs[0].Value.String() != "oak" || attrs[1].Value.Int64() != 7 || attrs[2].Value.Int64() != -2 || attrs[3].Value.Uint64() != 8 || attrs[4].Value.Float64() != 1.5 || !attrs[5].Value.Bool() || !attrs[6].Value.Time().Equal(when) || attrs[7].Value.Duration() != 3*time.Millisecond || attrs[8].Value.Any() != nil || !attrs[9].Value.Group()[0].Equal(attrs[0]) {
		t.Fatal("typed accessors")
	}
	if !slog.Int("n", 7).Equal(slog.Int64("n", 7)) || slog.Int64Value(7).Equal(slog.Uint64Value(7)) {
		t.Fatal("kind equality")
	}
	if got := slog.Int64Value(7).String(); got != "7" {
		t.Fatalf("String=%q", got)
	}
	// tag::kind-access[]
	v := slog.AnyValue(int16(7))
	if v.Kind() != slog.KindInt64 || v.Int64() != 7 {
		t.Fatalf("converted value=%v", v)
	}
	if _, ok := v.Any().(int64); !ok {
		t.Fatal("Any did not return int64")
	}
	// end::kind-access[]
	defer func() {
		if recover() == nil {
			t.Error("wrong typed accessor did not panic")
		}
	}()
	_ = v.Bool()
}

func TestFormattingBoundaries(t *testing.T) {
	var text, structured bytes.Buffer
	ctx := context.Background()
	r := slog.NewRecord(time.Time{}, slog.LevelInfo, "oak elm", 0)
	r.AddAttrs(slog.Group("job", slog.Int("count", 2)), slog.Group("", slog.Bool("accepted", true)), slog.Group("empty"), slog.Attr{})
	if err := slog.NewTextHandler(&text, nil).Handle(ctx, r); err != nil {
		t.Fatal(err)
	}
	if err := slog.NewJSONHandler(&structured, nil).Handle(ctx, r); err != nil {
		t.Fatal(err)
	}
	if want := "level=INFO msg=\"oak elm\" job.count=2 accepted=true\n"; text.String() != want {
		t.Fatalf("text=%q", text.String())
	}
	var got map[string]any
	if err := json.Unmarshal(structured.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"level": "INFO", "msg": "oak elm", "job": map[string]any{"count": float64(2)}, "accepted": true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON=%#v", got)
	}
}
