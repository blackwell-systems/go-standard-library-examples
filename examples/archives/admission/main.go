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

// This demonstration admits a small logical tree, not host paths.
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

// A deliberately narrow lowercase ASCII component grammar.
// Host resolution, reserved device names and aliases are separate policy.
func logicalName(raw string, directory bool) (string, error) {
	name := raw
	if directory {
		if !strings.HasSuffix(name, "/") {
			return "", errName
		}
		name = strings.TrimSuffix(name, "/")
	}
	if name == "." || !fs.ValidPath(name) {
		return "", errName
	}
	for _, part := range strings.Split(name, "/") {
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return "", errName
			}
		}
	}
	return name, nil
}

func (s *stage) check(raw string, directory bool, size uint64) (string, error) {
	name, err := logicalName(raw, directory)
	if err != nil {
		return "", err
	}
	if _, ok := s.nodes[name]; ok {
		return "", errConflict
	}
	// This policy requires each parent directory to precede its children.
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		if !s.nodes[name[:i]].directory {
			return "", errConflict
		}
	}
	if len(s.nodes) >= countCap || size > entryCap || size > uint64(totalCap-s.used) || directory && size != 0 {
		return "", errBudget
	}
	return name, nil
}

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
		if mode.Type() != 0 && mode.Type() != fs.ModeDir {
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

func example() ([]byte, error) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.WriteHeader(&tar.Header{Name: "dir/", Typeflag: tar.TypeDir, Mode: 0700}); err != nil {
		return nil, err
	}
	if err := w.WriteHeader(&tar.Header{Name: "dir/oak", Mode: 0600, Size: 3}); err != nil {
		return nil, err
	}
	if _, err := io.WriteString(w, "oak"); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func run(out io.Writer) error {
	input, err := example()
	if err != nil {
		return err
	}
	tree, err := admitTAR(input)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "admitted=%d dir/oak=%s\n", len(tree), tree["dir/oak"].body)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
