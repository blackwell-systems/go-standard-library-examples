package settings

import "testing"

func TestLabelAfterInitialization(t *testing.T) {
	if got := Label(); got != "ready:report" {
		t.Fatalf("Label() = %q, want ready:report", got)
	}
}
