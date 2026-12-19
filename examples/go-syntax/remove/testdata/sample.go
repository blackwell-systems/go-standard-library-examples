// Package sample reports a count.
package sample

// Keep returns the count.
func Keep() int { return 3 }

// Drop is no longer used.
func Drop() int { return 9 }

// List holds counts.
type List struct{ items []int }

// Drop empties the list.
func (l *List) Drop() { l.items = nil }
