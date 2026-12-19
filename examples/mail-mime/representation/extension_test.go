package representation

import (
	"mime"
	"slices"
	"testing"
)

func TestUnsupportedParameterCharset(t *testing.T) {
	for _, c := range []struct {
		input, want string
		present     bool
	}{
		{"attachment; filename*=x-unknown''oak", "", false},
		{"attachment; filename=plain; filename*=x-unknown''oak", "plain", true},
		{"attachment; filename*=utf-8''caf%C3%A9", "café", true},
	} {
		mt, p, err := mime.ParseMediaType(c.input)
		v, ok := p["filename"]
		if err != nil || mt != "attachment" || v != c.want || ok != c.present {
			t.Fatalf("%q: %s %v %v", c.input, mt, p, err)
		}
	}
}

func TestExtensionRegistration(t *testing.T) {
	// Synthetic name, isolated test binary; no OS database assumptions.
	// tag::extension-lookup[]
	const ext = ".gobookmailfixtureiv"
	const typ = "application/x-gobook-mail-fixture-iv"
	if err := mime.AddExtensionType(ext, typ); err != nil {
		t.Fatal(err)
	}
	if got := mime.TypeByExtension(ext); got != typ {
		t.Fatal(got)
	}
	exts, err := mime.ExtensionsByType(typ)
	if err != nil || !slices.Contains(exts, ext) {
		t.Fatalf("extensions=%v error=%v", exts, err)
	}
	// end::extension-lookup[]
	if err := mime.AddExtensionType("missing-dot", typ); err == nil {
		t.Fatal("accepted extension without dot")
	}
}
