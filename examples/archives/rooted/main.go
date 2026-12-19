package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// tarOf returns an archive with the given entries. A regular file whose
// size fits in memory gets that many letters x as its body; the archive
// ends directly after the header of a larger one.
func tarOf(headers ...tar.Header) func(*extractor) error {
	return func(x *extractor) error {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		for _, h := range headers {
			if err := w.WriteHeader(&h); err != nil {
				return err
			}
			if h.Size > 1<<20 {
				return x.fromTAR(&b)
			}
			if _, err := io.WriteString(w, strings.Repeat("x", int(h.Size))); err != nil {
				return err
			}
		}
		if err := w.Close(); err != nil {
			return err
		}
		return x.fromTAR(&b)
	}
}

func file(name string, size int64) tar.Header {
	return tar.Header{Name: name, Size: size}
}

func link(name, target string) tar.Header {
	return tar.Header{Name: name, Typeflag: tar.TypeSymlink, Linkname: target}
}

func hardLink(name, target string) tar.Header {
	return tar.Header{Name: name, Typeflag: tar.TypeLink, Linkname: target}
}

func pipe(name string) tar.Header {
	return tar.Header{Name: name, Typeflag: tar.TypeFifo}
}

type member struct {
	name string
	mode fs.FileMode
	size int // number of letters x in the body
}

// zipOf returns a compressed archive with the given entries.
func zipOf(members ...member) func(*extractor) error {
	return func(x *extractor) error {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for _, m := range members {
			h := &zip.FileHeader{Name: m.name, Method: zip.Deflate}
			h.SetMode(m.mode)
			f, err := w.CreateHeader(h)
			if err != nil {
				return err
			}
			if _, err := io.WriteString(f, strings.Repeat("x", m.size)); err != nil {
				return err
			}
		}
		if err := w.Close(); err != nil {
			return err
		}
		return x.fromZIP(bytes.NewReader(b.Bytes()), int64(b.Len()))
	}
}

// list prints the mode, name and size of every file and directory in dir.
func list(out io.Writer, dir string) error {
	return fs.WalkDir(os.DirFS(dir), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			fmt.Fprintf(out, "  %v %s/\n", info.Mode(), name)
		} else {
			fmt.Fprintf(out, "  %v %s %d bytes\n", info.Mode(), name, info.Size())
		}
		return nil
	})
}

func run(out io.Writer) (err error) {
	parent, err := os.MkdirTemp("", "archive-example-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(parent)) }()

	// tag::cases[]
	setuid := fs.ModeSetuid | 0755
	cases := []struct {
		about string
		fill  func(*extractor) error
	}{
		{"TAR file", tarOf(file("docs/Plan.txt", 5))},
		{"ZIP setuid", zipOf(member{"bin/tool", setuid, 5})},
		{"parent path", tarOf(file("../key", 5))},
		{"absolute path", tarOf(file("/etc/hosts", 5))},
		{"symbolic link", tarOf(link("docs", "/etc"), file("docs/a", 5))},
		{"hard link", tarOf(hardLink("key", "../key"))},
		{"named pipe", tarOf(pipe("pipe"))},
		{"same name", tarOf(file("a", 5), file("a", 5))},
		{"case only", tarOf(file("Docs/a", 5), file("docs/b", 5))},
		{"false size", tarOf(file("big", 1<<40))},
		{"ZIP expansion", zipOf(member{"big", 0600, 1 << 20})},
		{"ZIP parent path", zipOf(member{"../../key", 0600, 5})},
		{"ZIP link", zipOf(member{"docs", fs.ModeSymlink, 4})},
	}
	// end::cases[]

	// tag::use[]
	lim := limits{names: 10, entry: 1000, total: 2000, input: 64 << 10}
	for _, c := range cases {
		dir, err := extract(parent, lim, c.fill)
		fmt.Fprintf(out, "%s: err=%v\n", c.about, err)
		if err != nil {
			continue
		}
		if err := list(out, dir); err != nil {
			return err
		}
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
	}
	// end::use[]
	rest, err := os.ReadDir(parent)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "directories left behind:", len(rest))
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
