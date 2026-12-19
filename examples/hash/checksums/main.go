package main

import (
	"fmt"
	"hash/adler32"
	"hash/crc32"
	"hash/crc64"
)

// tag::vectors[]
func main() {
	p := []byte("123456789")
	fmt.Printf("Adler-32: %08x\n", adler32.Checksum(p))
	fmt.Printf("CRC-32 IEEE: %08x\n", crc32.ChecksumIEEE(p))
	c := crc32.MakeTable(crc32.Castagnoli)
	fmt.Printf("CRC-32 Castagnoli: %08x\n", crc32.Checksum(p, c))
	k := crc32.MakeTable(crc32.Koopman)
	fmt.Printf("CRC-32 Koopman: %08x\n", crc32.Checksum(p, k))
	iso := crc64.MakeTable(crc64.ISO)
	ecma := crc64.MakeTable(crc64.ECMA)
	fmt.Printf("CRC-64 ISO: %016x\n", crc64.Checksum(p, iso))
	fmt.Printf("CRC-64 ECMA polynomial: %016x\n",
		crc64.Checksum(p, ecma))
}

// end::vectors[]
