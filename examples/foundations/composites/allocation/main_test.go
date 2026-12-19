package main

import "testing"

func TestNewExpression(t *testing.T) {
	p := new(123)
	if *p != 123 {
		t.Fatal("new expression did not initialize its value")
	}
	s := []int{1, 2}
	q := new(s)
	(*q)[0] = 9
	if s[0] != 9 {
		t.Fatal("new expression must preserve slice sharing")
	}
	*q = nil
	if len(s) != 2 {
		t.Fatal("new variable must be independent")
	}
}
