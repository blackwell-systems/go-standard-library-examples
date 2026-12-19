package main

import _ "embed"

//go:embed missing.txt
var missing string

func main() {}
