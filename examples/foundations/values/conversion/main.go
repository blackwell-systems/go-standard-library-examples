package main

import "fmt"

// tag::example[]
func main() {
	s := "Aé"
	b := []byte(s)
	b[0] = 'B'
	t := string(b)
	b[0] = 'C'
	r := []rune(s)
	r[1] = '界'
	fmt.Printf("original: %q, copied: %q\n", s, t)
	fmt.Printf("bytes: %q, runes: %q\n", b, string(r))
	fmt.Printf("integer: %q\n", string(rune(65)))
	fmt.Printf("escapes: % x / % x\n", "\xff", "\u00ff")
	fmt.Printf("raw: %q, interpreted: %q\n", `a\nb`, "a\nb")
}

// end::example[]
