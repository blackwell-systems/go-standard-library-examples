package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// tag::root-read[]
const maxAsset = 1 << 20

func readAsset(dir, name string) ([]byte, error) {
	f, err := os.OpenInRoot(dir, name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxAsset+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxAsset {
		return nil, errors.New("asset too large")
	}
	return data, nil
}

// end::root-read[]

// tag::root-view[]
func report(w io.Writer, source fs.FS, names ...string) {
	for _, name := range names {
		data, err := fs.ReadFile(source, name)
		fmt.Fprintf(w, "%s: %q %v\n", name, data, err)
	}
}

// end::root-view[]

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "book-root-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	// tag::root-tree[]
	assets := filepath.Join(dir, "assets")
	if err := os.Mkdir(assets, 0o700); err != nil {
		return err
	}
	for name, text := range map[string]string{"assets/a": "A", "key": "K"} {
		name = filepath.Join(dir, filepath.FromSlash(name))
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			return err
		}
	}
	err = os.Symlink("../key", filepath.Join(assets, "link"))
	if err != nil {
		return err
	}
	for _, name := range []string{"a", "../key", "link"} {
		data, err := readAsset(assets, name)
		fmt.Fprintf(w, "%s: %q %v\n", name, data, err)
	}
	// end::root-tree[]
	// tag::root-views[]
	root, err := os.OpenRoot(assets)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, root.Close())
	}()
	fmt.Fprintln(w, "DirFS:")
	report(w, os.DirFS(assets), "a", "link")
	fmt.Fprintln(w, "Root.FS:")
	report(w, root.FS(), "a", "link")
	// end::root-views[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
