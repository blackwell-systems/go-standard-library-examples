package sample

import str "strings"

type Name = string
type Set[T comparable] map[T]bool

func (s Set[T]) Has(v T) bool { return s[v] }

func Join(sep string, a, b Name) string {
	return str.Join([]string{a, b}, sep)
}
