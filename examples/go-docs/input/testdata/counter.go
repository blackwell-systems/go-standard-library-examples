// Package counter counts items.
package counter

// Sizes of a batch.
const (
	Small = 10
	Large = 1000
)

// Counter stores a count. Its zero value is ready to use.
type Counter struct{ n int }

// New returns a counter that starts at start.
func New(start int) *Counter { return &Counter{start} }

// Value returns the current count.
func (c *Counter) Value() int { return c.n }

// Sum adds the counts of a and b.
func Sum(a, b *Counter) int { return a.n + b.n }

// BUG(ann): Sum panics if a or b is nil.

// hidden is for use inside the package.
func hidden() {}
