package main

import (
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSelection(t *testing.T) {
	memory := fstest.MapFS{"a.txt": {}, "b.log": {}, "sub/c.txt": {}}
	for _, source := range []fs.FS{memory, os.DirFS("testdata")} {
		names, err := selectNames(source, ".", func(name string) bool {
			return strings.HasSuffix(name, ".txt")
		})
		if err != nil || !reflect.DeepEqual(names, []string{"a.txt"}) {
			t.Fatalf("text selection: %v, %v", names, err)
		}
		names, err = selectNames(source, ".", nil)
		if err != nil || !reflect.DeepEqual(names, []string{"a.txt", "b.log"}) {
			t.Fatalf("all selection: %v, %v", names, err)
		}
		if _, err := selectNames(source, "missing", nil); err == nil {
			t.Fatal("missing directory must report failure")
		}
	}
}
