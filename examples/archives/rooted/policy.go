package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

var errName = errors.New("name outside host policy")
var errTree = errors.New("invalid admitted tree")

// Input is a private, already admitted tree. The caller must not mutate it
// or its body slices while materialization is in progress.
type node struct {
	directory bool
	body      []byte
}

type planned struct {
	host string
	node node
}

func reserved(part string) bool {
	switch part {
	case "con", "prn", "aux", "nul":
		return true
	}
	return len(part) == 4 && (strings.HasPrefix(part, "com") ||
		strings.HasPrefix(part, "lpt")) && part[3] >= '1' && part[3] <= '9'
}

func hostName(name string) (string, error) {
	if name == "." || !fs.ValidPath(name) {
		return "", errName
	}
	for _, part := range strings.Split(name, "/") {
		if reserved(part) {
			return "", errName
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return "", errName
			}
		}
	}
	return filepath.Localize(name)
}

func plan(tree map[string]node) ([]planned, error) {
	names := make([]string, 0, len(tree))
	for name := range tree {
		names = append(names, name)
	}
	sort.Strings(names) // every parent is a strict prefix of its children
	result := make([]planned, 0, len(names))
	for _, name := range names {
		host, err := hostName(name)
		if err != nil {
			return nil, err
		}
		n := tree[name]
		if n.directory && len(n.body) != 0 {
			return nil, errTree
		}
		if p := path.Dir(name); p != "." && !tree[p].directory {
			return nil, errTree
		}
		result = append(result, planned{host: host, node: n})
	}
	return result, nil
}

// tag::owned[]
func writeOwned(w io.WriteCloser, body []byte) error {
	_, err := io.Copy(w, bytes.NewReader(body))
	return errors.Join(err, w.Close())
}

// end::owned[]

// parent is controlled by the caller, not supplied by archive metadata.
// No untrusted party may rename or modify the parent or private stage.
// tag::stage[]
func withStage(parent string, fill func(string) error) (string, error) {
	stage, err := os.MkdirTemp(parent, "archive-")
	if err != nil {
		return "", err
	}
	if err := fill(stage); err != nil {
		return "", errors.Join(err, os.RemoveAll(stage))
	}
	return stage, nil // transfer private-stage ownership
}

// end::stage[]
