//go:build failing

package reporting

import "testing"

// tag::failure-child[]
func requireName(t *testing.T, name string) {
	t.Helper()
	if name == "" {
		t.Fatal("record has no name")
	}
}

func TestRecord(t *testing.T) {
	t.Cleanup(func() { t.Log("cleanup") })
	defer func() { t.Log("deferred call") }()

	name, count := "", 2
	if count != 3 {
		t.Errorf("count = %d, want 3", count)
	}
	t.Log("still running")
	requireName(t, name)
	t.Log("not reached")
}

// end::failure-child[]
