package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::populate[]
func populate(root *os.Root, entries []planned) error {
	for _, e := range entries {
		if e.node.directory {
			if err := root.Mkdir(e.host, 0700); err != nil {
				return err
			}
			continue
		}
		f, err := root.OpenFile(e.host,
			os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		if err := writeOwned(f, e.node.body); err != nil {
			return err
		}
	}
	return nil
}

// end::populate[]

func materialize(parent string, tree map[string]node) (string, error) {
	entries, err := plan(tree)
	if err != nil {
		return "", err
	}
	return withStage(parent, func(dir string) error {
		root, err := os.OpenRoot(dir)
		if err != nil {
			return err
		}
		return errors.Join(populate(root, entries), root.Close())
	})
}

func run(out io.Writer) (err error) {
	parent, err := os.MkdirTemp("", "archive-example-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(parent)) }()
	tree := map[string]node{"dir": {directory: true}, "dir/oak": {body: []byte("oak")}}
	stage, err := materialize(parent, tree)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(stage)
	if err != nil {
		return err
	}
	body, readErr := root.ReadFile("dir/oak")
	if err := errors.Join(readErr, root.Close()); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "staged dir/oak=%s\n", body)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
