//go:build go1.24

package policy

import (
	"context"
	"log/slog"
	"testing"
)

func TestNativeAppendAndDiscard(t *testing.T) {
	prefix := []byte("level=")
	out, err := (slog.LevelInfo + 2).AppendText(prefix)
	if err != nil || string(out) != "level=INFO+2" {
		t.Fatalf("append=%q %v", out, err)
	}
	var v slog.LevelVar
	v.Set(slog.LevelWarn)
	out, err = v.AppendText([]byte("minimum="))
	if err != nil || string(out) != "minimum=WARN" {
		t.Fatalf("append=%q %v", out, err)
	}
	h := slog.DiscardHandler
	if h.Enabled(context.Background(), slog.LevelError) {
		t.Fatal("discard enabled")
	}
	if h.WithAttrs([]slog.Attr{slog.String("s", "oak")}).WithGroup("job").Enabled(context.Background(), slog.LevelInfo) {
		t.Fatal("derived discard enabled")
	}
}
