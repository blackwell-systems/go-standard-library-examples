package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
)

func run(w io.Writer) error {
	// tag::byte-spans[]
	input := "aéz 42"
	word := regexp.MustCompile(`\p{L}+`)
	span := word.FindStringIndex(input)
	if span == nil {
		return errors.New("no word")
	}
	fmt.Fprintf(w, "word: %v %q\n", span, input[span[0]:span[1]])

	for _, re := range []*regexp.Regexp{
		regexp.MustCompile("x*"), word,
	} {
		index := re.FindStringIndex("42")
		fmt.Fprintf(w, "%s: text=%q index=%v nil=%t\n",
			re, re.FindString("42"), index, index == nil)
	}
	// end::byte-spans[]

	// tag::source-bytes[]
	buffer := []byte("id=17")
	found := regexp.MustCompile(`\d+`).Find(buffer)
	kept := slices.Clone(found)
	copy(buffer, "id=99")
	fmt.Fprintf(w, "found=%s kept=%s\n", found, kept)

	invalid := []byte("a\xffb")
	fmt.Fprintf(w, "invalid byte: %v\n",
		regexp.MustCompile(".").FindAllIndex(invalid, -1))
	// end::source-bytes[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
