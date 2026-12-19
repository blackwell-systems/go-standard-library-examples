package main

import "structs"

type payload struct {
	A byte
	B uint64
}

type outer struct {
	_ structs.HostLayout
	P payload
}

//go:wasmimport env consume
func consume(p *outer)

func main() {
	consume(&outer{})
}
