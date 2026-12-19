package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
)

const secret = "s3cr3t"

type groupToken struct{}

func (groupToken) LogValue() slog.Value {
	return slog.GroupValue(slog.String("raw", secret))
}

func TestRedactEveryRequestToken(t *testing.T) {
	cases := map[string]func(*slog.Logger){
		"group": func(l *slog.Logger) {
			l.Info("m", slog.Group("request", "token", secret), "after", 1)
		},
		"derived": func(l *slog.Logger) {
			l.WithGroup("request").Info("m", "token", secret)
		},
		"enclosed": func(l *slog.Logger) {
			l.WithGroup("api").Info("m", slog.Group("request", "token", secret))
		},
		"derived attribute": func(l *slog.Logger) {
			l.WithGroup("request").With("token", secret).Info("m", "id", 1)
		},
		"nested": func(l *slog.Logger) {
			l.Info("m", slog.Group("request", slog.Group("auth", "token", secret)))
		},
		"token is group": func(l *slog.Logger) {
			l.Info("m", slog.Group("request", slog.Group("token", "raw", secret)))
		},
		"token resolves to group": func(l *slog.Logger) {
			l.Info("m", slog.Group("request", "token", groupToken{}))
		},
	}
	for name, logTo := range cases {
		t.Run(name, func(t *testing.T) {
			var b bytes.Buffer
			opts := &slog.HandlerOptions{ReplaceAttr: redact}
			logTo(slog.New(slog.NewJSONHandler(&b, opts)))
			if !json.Valid(b.Bytes()) {
				t.Fatalf("invalid JSON: %s", b.String())
			}
			if bytes.Contains(b.Bytes(), []byte(secret)) ||
				!bytes.Contains(b.Bytes(), []byte("REDACTED")) {
				t.Fatalf("record: %s", b.String())
			}
		})
	}
}

func TestRedactLeavesOtherTokens(t *testing.T) {
	var b bytes.Buffer
	opts := &slog.HandlerOptions{ReplaceAttr: redact}
	l := slog.New(slog.NewJSONHandler(&b, opts))
	l.WithGroup("token").Info("m",
		slog.Group("public", "token", "visitor"),
		slog.Group("request", "id", "oak"))
	if bytes.Contains(b.Bytes(), []byte("REDACTED")) {
		t.Fatalf("record: %s", b.String())
	}
}
