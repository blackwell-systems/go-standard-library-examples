// Package input holds the source files that the go/doc programs read.
package input

import _ "embed"

// Counter is the text of counter.go.
//
//go:embed testdata/counter.go
var Counter string

// CounterTest is the text of counter_test.go.
//
//go:embed testdata/counter_test.go
var CounterTest string
