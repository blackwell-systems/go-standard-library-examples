package main

import (
	"archive/tar"
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

var (
	errName     = errors.New("name not allowed")
	errKind     = errors.New("kind of entry not allowed")
	errConflict = errors.New("name conflicts with an earlier entry")
	errLimit    = errors.New("limit exceeded")
	errTrailing = errors.New("data after the end of the archive")
)

// tag::types[]
// limits are small positive values chosen by the program.
type limits struct {
	names int   // files and directories
	entry int64 // bytes written to one file
	total int64 // bytes written to all files
	input int64 // bytes of the uncompressed TAR stream
}

type claimed struct {
	name string
	dir  bool
}

type extractor struct {
	root  *os.Root
	lim   limits
	left  int64              // remaining part of lim.total
	names map[string]claimed // keys are lowercase
}

// end::types[]

// tag::stage[]
// extract creates a private directory below parent and lets fill write
// to it. It returns the directory only if everything succeeded.
func extract(
	parent string, lim limits, fill func(*extractor) error,
) (dir string, err error) {
	dir, err = os.MkdirTemp(parent, "extract-")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(dir))
			dir = ""
		}
	}()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return dir, err
	}
	x := &extractor{
		root: root, lim: lim, left: lim.total,
		names: make(map[string]claimed),
	}
	return dir, errors.Join(fill(x), root.Close())
}

// end::stage[]

// tag::claim[]
// claim records a name and its parent directories.
func (x *extractor) claim(name string, dir bool) error {
	if len(name) > 200 || name == "." ||
		strings.Contains(name, `\`) ||
		strings.ContainsFunc(name, unicode.IsControl) {
		return errName
	}
	if _, err := filepath.Localize(name); err != nil {
		return errName
	}
	for p := name; p != "."; p = path.Dir(p) {
		key := strings.ToLower(p)
		old, ok := x.names[key]
		if ok && (!dir || !old.dir || old.name != p) {
			return errConflict
		}
		x.names[key] = claimed{p, dir}
		dir = true // every parent is a directory
	}
	if len(x.names) > x.lim.names {
		return errLimit
	}
	return nil
}

// end::claim[]

// tag::add[]
// add creates a directory, or a file with the contents of body.
func (x *extractor) add(name string, dir bool, body io.Reader) error {
	if err := x.claim(name, dir); err != nil {
		return err
	}
	host := filepath.FromSlash(name)
	if dir {
		return x.root.MkdirAll(host, 0700)
	}
	err := x.root.MkdirAll(filepath.Dir(host), 0700)
	if err != nil {
		return err
	}
	f, err := x.root.OpenFile(host,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	limit := min(x.lim.entry, x.left)
	n, err := io.Copy(f, io.LimitReader(body, limit+1))
	x.left -= n
	if n > limit {
		err = errLimit
	}
	return errors.Join(err, f.Close())
}

// end::add[]

// tag::tar[]
func (x *extractor) fromTAR(src io.Reader) error {
	in := &capped{r: src, left: x.lim.input}
	r := tar.NewReader(in)
	for {
		h, err := r.Next()
		if err == io.EOF {
			return finish(in)
		}
		if err != nil {
			return err
		}
		name, dir := h.Name, h.Typeflag == tar.TypeDir
		if dir {
			name = strings.TrimSuffix(name, "/")
		}
		if !dir && h.Typeflag != tar.TypeReg {
			err = errKind
		} else {
			err = x.add(name, dir, r)
		}
		if err != nil {
			return fmt.Errorf("%.60q: %w", h.Name, err)
		}
	}
}

// end::tar[]

// tag::zip[]
func (x *extractor) fromZIP(src io.ReaderAt, size int64) error {
	r, err := zip.NewReader(src, size)
	if err != nil {
		return err
	}
	for _, f := range r.File {
		if err := x.entry(f); err != nil {
			return fmt.Errorf("%.60q: %w", f.Name, err)
		}
	}
	return nil
}

func (x *extractor) entry(f *zip.File) error {
	name, dir := strings.CutSuffix(f.Name, "/")
	kind, encrypted := f.Mode().Type(), f.Flags&1 != 0
	if encrypted || dir && kind != fs.ModeDir || !dir && kind != 0 {
		return errKind
	}
	if dir {
		return x.add(name, true, nil)
	}
	body, err := f.Open()
	if err != nil {
		return err
	}
	return errors.Join(x.add(name, false, body), body.Close())
}

// end::zip[]

// capped fails with errLimit when r supplies more than left bytes.
type capped struct {
	r    io.Reader
	left int64
}

func (c *capped) Read(p []byte) (int, error) {
	if c.left < 0 {
		return 0, errLimit
	}
	if int64(len(p)) > c.left+1 {
		p = p[:c.left+1]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	if c.left < 0 {
		return n - 1, errLimit
	}
	return n, err
}

// finish reads what follows the end of an archive. Only zero bytes may.
func finish(r io.Reader) error {
	buf := make([]byte, 512)
	for {
		n, err := r.Read(buf)
		for _, b := range buf[:n] {
			if b != 0 {
				return errTrailing
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
