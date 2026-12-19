// tag::label[]

// Package reading constructs text labels for readings.
package reading

// Label returns a text label for n.
func Label(n int) string {
	return format(n)
}

// end::label[]
