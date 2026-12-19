package formstate

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"os"
	"strings"
	"testing"
)

func isolatedTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	t.Setenv("TMP", dir)
	t.Setenv("TEMP", dir)
	if os.TempDir() != dir {
		t.Fatalf("temp directory=%q want %q", os.TempDir(), dir)
	}
	return dir
}

func makeForm(t *testing.T, value string) (*bytes.Buffer, string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for _, c := range []struct{ name, body string }{{"oak.txt", "oak"}, {"elm.txt", "elm"}} {
		p, err := w.CreateFormFile("records", c.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(p, c.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.WriteField("note", value); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &b, w.Boundary()
}

func entries(t *testing.T, dir string) int {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return len(es)
}

func TestSpillAndRemove(t *testing.T) {
	dir := isolatedTemp(t)
	b, boundary := makeForm(t, "note")
	// tag::spill-ownership[]
	form, err := multipart.NewReader(b, boundary).ReadForm(0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := form.RemoveAll(); err != nil {
			t.Error(err)
		}
	})
	if len(form.File["records"]) != 2 {
		t.Fatal(form.File)
	}
	// end::spill-ownership[]
	if entries(t, dir) == 0 {
		t.Fatal("expected temporary storage")
	}
	for i, fh := range form.File["records"] {
		f, err := fh.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, readErr := io.ReadAll(f)
		closeErr := f.Close()
		want := []string{"oak", "elm"}[i]
		if string(data) != want || fh.Size != int64(len(want)) || readErr != nil || closeErr != nil {
			t.Fatalf("data=%q size=%d read=%v close=%v", data, fh.Size, readErr, closeErr)
		}
	}
	if err := form.RemoveAll(); err != nil {
		t.Fatal(err)
	}
	if entries(t, dir) != 0 {
		t.Fatal("temporary storage remains")
	}
}

func TestFailureRemovesSpilledFiles(t *testing.T) {
	dir := isolatedTemp(t)
	b, boundary := makeForm(t, strings.Repeat("x", (10<<20)+1))
	form, err := multipart.NewReader(b, boundary).ReadForm(0)
	if form != nil {
		t.Cleanup(func() {
			if err := form.RemoveAll(); err != nil {
				t.Error(err)
			}
		})
	}
	if form != nil || !errors.Is(err, multipart.ErrMessageTooLarge) {
		t.Fatalf("form=%v err=%v", form != nil, err)
	}
	if entries(t, dir) != 0 {
		t.Fatal("temporary storage remains after failure")
	}
}
