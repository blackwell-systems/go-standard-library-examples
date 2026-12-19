package response

import (
	"strings"
	"testing"
)

// Overlay this file on the exact fixture II response package.
func TestUnsupportedEncodingReadableInput(t *testing.T) {
	for _, coding := range []string{"br", "gzip, identity", "GZIP"} {
		t.Run(coding, func(t *testing.T) {
			r, o := packet(strings.NewReader("abc"), coding)
			b, e := Admit(r, 3, 3)
			if b != nil || e == nil || e.Error() != "unsupported content encoding" || o.closed != 1 {
				t.Fatalf("bytes=%q error=%v closes=%d", b, e, o.closed)
			}
		})
	}
}
