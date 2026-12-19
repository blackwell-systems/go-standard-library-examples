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

var (
	errName     = errors.New("name outside policy")
	errKind     = errors.New("entry kind outside policy")
	errConflict = errors.New("entry conflict")
	errBudget   = errors.New("archive budget exceeded")
)

const (
	inputCap = 16 << 10
	entryCap = 8
	totalCap = 12
	countCap = 6
)

type node struct {
	directory bool
	body      []byte
}

type stage struct {
	nodes map[string]node
	used  int64
}

// logicalName returns the name of an entry without the slash that ends the
// name of a directory. Its components consist of lowercase ASCII letters,
// digits, dots, hyphens and underscores and neither begin nor end in a dot.
func logicalName(raw string, directory bool) (string, error) {
	name := raw
	if directory {
		if !strings.HasSuffix(name, "/") {
			return "", errName
		}
		name = strings.TrimSuffix(name, "/")
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part[0] == '.' || part[len(part)-1] == '.' {
			return "", errName
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '_') {
				return "", errName
			}
		}
	}
	return name, nil
}

// tag::check[]
func (s *stage) check(
	raw string, directory bool, size uint64,
) (string, error) {
	name, err := logicalName(raw, directory)
	if err != nil {
		return "", err
	}
	if _, ok := s.nodes[name]; ok {
		return "", errConflict
	}
	// Each parent directory must precede its children.
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		if !s.nodes[name[:i]].directory {
			return "", errConflict
		}
	}
	if len(s.nodes) >= countCap || size > entryCap ||
		size > uint64(totalCap-s.used) || directory && size != 0 {
		return "", errBudget
	}
	return name, nil
}

// end::check[]

// tag::body[]
func (s *stage) read(name string, r io.Reader, size uint64) error {
	limit := min(int64(entryCap), totalCap-s.used)
	p, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return err
	}
	if int64(len(p)) > limit {
		return errBudget
	}
	if uint64(len(p)) != size {
		return io.ErrUnexpectedEOF
	}
	s.nodes[name] = node{body: p}
	s.used += int64(len(p))
	return nil
}

// end::body[]

func admitTAR(input []byte) (map[string]node, error) {
	if len(input) > inputCap {
		return nil, errBudget
	}
	s := stage{nodes: make(map[string]node)}
	r := tar.NewReader(bytes.NewReader(input))
	for {
		h, err := r.Next()
		if err == io.EOF {
			return s.nodes, nil
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeDir {
			return nil, errKind
		}
		dir := h.Typeflag == tar.TypeDir
		name, err := s.check(h.Name, dir, uint64(h.Size))
		if err != nil {
			return nil, err
		}
		if dir {
			s.nodes[name] = node{directory: true}
			continue
		}
		if err := s.read(name, r, uint64(h.Size)); err != nil {
			return nil, err
		}
	}
}

func admitZIP(input []byte) (map[string]node, error) {
	if len(input) > inputCap {
		return nil, errBudget
	}
	r, err := zip.NewReader(bytes.NewReader(input), int64(len(input)))
	if err != nil {
		return nil, err
	}
	s := stage{nodes: make(map[string]node)}
	for _, f := range r.File {
		mode := f.Mode()
		encrypted := f.Flags&1 != 0
		if encrypted || mode.Type() != 0 && mode.Type() != fs.ModeDir {
			return nil, errKind
		}
		dir := mode.IsDir()
		if dir && (f.Method != zip.Store || f.CompressedSize64 != 0 || f.CRC32 != 0) {
			return nil, errKind
		}
		name, err := s.check(f.Name, dir, f.UncompressedSize64)
		if err != nil {
			return nil, err
		}
		if dir {
			s.nodes[name] = node{directory: true}
			continue
		}
		if err := readZIP(&s, name, f); err != nil {
			return nil, err
		}
	}
	return s.nodes, nil
}

// tag::zipbody[]
func readZIP(s *stage, name string, f *zip.File) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	err = s.read(name, r, f.UncompressedSize64)
	return errors.Join(err, r.Close())
}

// end::zipbody[]

// archiveTAR writes one entry for each header. The body of a regular file
// consists of as many letters x as its size requires.
func archiveTAR(headers ...tar.Header) ([]byte, error) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, h := range headers {
		if err := w.WriteHeader(&h); err != nil {
			return nil, err
		}
		if _, err := io.WriteString(w, strings.Repeat("x", int(h.Size))); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// damagedZIP returns an archive of two stored files. The second was changed
// after its checksum had been written.
func damagedZIP() ([]byte, error) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, name := range []string{"oak", "elm"} {
		f, err := w.CreateHeader(&zip.FileHeader{Name: name})
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(f, name); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	p := b.Bytes()
	r, err := zip.NewReader(bytes.NewReader(p), int64(len(p)))
	if err != nil {
		return nil, err
	}
	off, err := r.File[1].DataOffset()
	if err != nil {
		return nil, err
	}
	p[off] = 'x'
	return p, nil
}

func run(out io.Writer) error {
	dir := tar.Header{Name: "dir/", Typeflag: tar.TypeDir}
	file := tar.Header{Name: "dir/a.txt", Size: 3}
	link := tar.Header{
		Name: "dir", Typeflag: tar.TypeSymlink, Linkname: "/etc",
	}
	// tag::admit-use[]
	for _, c := range []struct {
		about   string
		entries []tar.Header
	}{
		{"directory and file", []tar.Header{dir, file}},
		{"no parent entry", []tar.Header{file}},
		{"parent path", []tar.Header{{Name: "../key"}}},
		{"link", []tar.Header{link}},
		{"same name twice", []tar.Header{{Name: "oak"}, {Name: "oak"}}},
		{"nine bytes", []tar.Header{{Name: "oak", Size: 9}}},
	} {
		input, err := archiveTAR(c.entries...)
		if err != nil {
			return err
		}
		tree, err := admitTAR(input)
		fmt.Fprintf(out, "%s: %d nodes, err=%v\n", c.about, len(tree), err)
	}
	// end::admit-use[]
	input, err := damagedZIP()
	if err != nil {
		return err
	}
	tree, err := admitZIP(input)
	fmt.Fprintf(out, "ZIP with a damaged second entry: %d nodes, err=%v\n", len(tree), err)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
