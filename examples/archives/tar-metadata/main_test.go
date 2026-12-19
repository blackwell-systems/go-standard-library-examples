package main

import (
	"archive/tar"
	"bytes"
	"io"
	"io/fs"
	"strings"
	"testing"
	"time"
)

func TestPAXRecord(t *testing.T) {
	b, err := paxArchive()
	if err != nil {
		t.Fatal(err)
	}
	if b[156] != tar.TypeXHeader || string(b[512:525]) != "13 path=a/β\n" {
		t.Fatal("PAX record")
	}
	r := tar.NewReader(bytes.NewReader(b))
	h, err := r.Next()
	if err != nil || h.Name != "a/β" || h.Format != tar.FormatPAX || h.PAXRecords["path"] != h.Name {
		t.Fatal(h, err)
	}
	if _, err := r.Next(); err != io.EOF {
		t.Fatal(err)
	}
}

func TestFormatSelection(t *testing.T) {
	for _, tc := range []struct {
		format tar.Format
		ok     bool
	}{
		{tar.FormatUSTAR, false}, {tar.FormatPAX, true},
		{tar.FormatGNU, true}, {tar.FormatUnknown, true},
	} {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		name := strings.Repeat("a", 101)
		err := w.WriteHeader(&tar.Header{Name: name, Format: tc.format})
		if (err == nil) != tc.ok {
			t.Fatal(tc.format, err)
		}
		if !tc.ok {
			continue
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		h, err := tar.NewReader(&b).Next()
		if err != nil || h.Name != name {
			t.Fatal(h, err)
		}
	}
}

func TestTimePolicy(t *testing.T) {
	stamp := time.Unix(100, 750000000).UTC()
	for _, f := range []tar.Format{tar.FormatUnknown, tar.FormatPAX} {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		if err := w.WriteHeader(&tar.Header{Name: "a", Format: f, ModTime: stamp, AccessTime: stamp}); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		h, err := tar.NewReader(&b).Next()
		if err != nil {
			t.Fatal(err)
		}
		if f == tar.FormatUnknown && (!h.ModTime.Equal(stamp.Round(time.Second)) || !h.AccessTime.IsZero()) {
			t.Fatal(h)
		}
		if f == tar.FormatPAX && (!h.ModTime.Equal(stamp) || !h.AccessTime.Equal(stamp)) {
			t.Fatal(h)
		}
	}
}

func TestMetadataProjection(t *testing.T) {
	h := &tar.Header{Name: "dir/item", Mode: 0640, Size: 3, Typeflag: tar.TypeReg, ModTime: time.Unix(100, 0)}
	info := h.FileInfo()
	if info.Name() != "item" || info.Mode().Perm() != 0640 || !info.Mode().IsRegular() || info.Size() != 3 {
		t.Fatal(info)
	}
	back, err := tar.FileInfoHeader(info, "")
	if err != nil || back.Mode != 0640 || back.Size != 3 || back.Typeflag != tar.TypeReg {
		t.Fatal(back, err)
	}
	link := (&tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "item"}).FileInfo()
	if link.Mode()&fs.ModeSymlink == 0 || link.Mode().IsRegular() {
		t.Fatal(link)
	}
}
