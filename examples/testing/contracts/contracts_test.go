package contracts

import (
	"bytes"
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"testing/iotest"
)

// tag::reader-contract[]
func TestReaderContract(t *testing.T) {
	data := []byte("oak\nash\n")
	r := strings.NewReader(string(data))
	if err := iotest.TestReader(r, data); err != nil {
		t.Fatal(err)
	}
	for _, wrap := range []func(io.Reader) io.Reader{
		iotest.OneByteReader, iotest.HalfReader, iotest.DataErrReader,
	} {
		got, err := io.ReadAll(wrap(bytes.NewReader(data)))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("read %q: %v", got, err)
		}
	}
}

// end::reader-contract[]

// tag::filesystem-contract[]
func TestFilesystemContract(t *testing.T) {
	files := fstest.MapFS{
		"reports/oak.txt": {Data: []byte("oak\n")},
		"reports/ash.txt": {Data: []byte("ash\n")},
		"latest": {
			Data: []byte("reports/oak.txt"), Mode: fs.ModeSymlink,
		},
	}
	err := fstest.TestFS(files, "reports/oak.txt", "latest")
	if err != nil {
		t.Fatal(err)
	}
	if err := fstest.TestFS(files, "reports/missing.txt"); err == nil {
		t.Fatal("missing expected file was not detected")
	}
	data, err := fs.ReadFile(files, "latest")
	if err != nil || string(data) != "oak\n" {
		t.Fatalf("content %q: %v", data, err)
	}
	info, err := files.Lstat("latest")
	if err != nil || info.Mode().Type() != fs.ModeSymlink {
		t.Fatalf("link: %v, %v", info, err)
	}
}

// end::filesystem-contract[]

func TestCleanupOrder(t *testing.T) {
	var order []string
	t.Run("scope", func(t *testing.T) {
		t.Cleanup(func() { order = append(order, "parent-first") })
		t.Cleanup(func() { order = append(order, "parent-last") })
		t.Run("child", func(t *testing.T) {
			t.Cleanup(func() { order = append(order, "child-cleanup") })
			defer func() { order = append(order, "child-defer") }()
			order = append(order, "child-body")
		})
		order = append(order, "parent-body")
	})
	want := "child-body,child-defer,child-cleanup,parent-body,parent-last,parent-first"
	if got := strings.Join(order, ","); got != want {
		t.Fatalf("order = %s", got)
	}
}
