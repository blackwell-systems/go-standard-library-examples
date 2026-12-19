package lifetime

import "testing"

// tag::lifetime[]
func TestParent(t *testing.T) {
	t.Cleanup(func() { t.Log("parent cleanup") })
	defer func() { t.Log("parent deferred call") }()

	t.Run("serial", func(t *testing.T) {
		t.Cleanup(func() { t.Log("serial cleanup") })
		t.Log("serial body")
	})
	t.Run("parallel", func(t *testing.T) {
		t.Parallel()
		t.Log("parallel body")
	})
	t.Log("end of parent body")
}

// end::lifetime[]
