package main

import (
	"fmt"
	"sort"
)

// tag::clone[]
func clone(src map[string][]int) map[string][]int {
	if src == nil {
		return nil
	}
	dst := make(map[string][]int, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// end::clone[]

// tag::example[]
func main() {
	src := map[string][]int{"b": {2}, "a": {1}}
	dst := clone(src)
	dst["a"][0] = 9
	delete(dst, "b")
	fmt.Println("shared element:", src["a"][0])
	fmt.Println("entry counts:", len(src), len(dst))
	keys := make([]string, 0, len(src))
	for k := range src {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, src[k])
	}
}

// end::example[]
