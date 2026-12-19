package main

import "fmt"

// tag::aliases[]
type Entries[T any] []T

func (e Entries[T]) Count() int { return len(e) }

type LegacyEntries[T any] = Entries[T]
type LocalEntries[T any] Entries[T]

// end::aliases[]

// tag::merge[]
type Mergeable[T Mergeable[T]] interface {
	Merge(T) T
}

func MergePair[T Mergeable[T]](a, b T) T {
	return a.Merge(b)
}

type Permissions uint8

func (p Permissions) Merge(q Permissions) Permissions {
	return p | q
}

// end::merge[]

func main() {
	// tag::example[]
	var old LegacyEntries[string] = Entries[string]{"a"}
	var current Entries[string] = old
	local := LocalEntries[string](current)
	fmt.Printf("%T %d\n", old, old.Count())
	fmt.Printf("%T %d\n", local, len(local))

	read, write := Permissions(1), Permissions(2)
	both := MergePair(read, write)
	fmt.Println(both, MergePair(both, read))
	// end::example[]
}
