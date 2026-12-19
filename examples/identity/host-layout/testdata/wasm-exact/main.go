package main

import "structs"

type point struct {
	_ structs.HostLayout
	A int32
	B int64
}

//go:wasmimport env consume
func consume(p *point)

func main() {
	consume(&point{})
}
