package main

import "structs"

type marker structs.HostLayout

type point struct {
	_ marker
	A int32
	B int64
}

//go:wasmimport env consume
func consume(p *point)

func main() {
	consume(&point{})
}
