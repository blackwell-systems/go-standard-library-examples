// tag::test[]
package reading

import "testing"

func TestLabel(t *testing.T) {
	want := "reading: 18"
	if got := Label(18); got != want {
		t.Fatalf("Label(18) = %q, want %q", got, want)
	}
}

// end::test[]
