package supplement

import (
	"hash"
	"hash/crc32"
	"hash/crc64"
	"testing"
)

func TestExplicitCRCInterfacesAndTables(t *testing.T) {
	data := []byte("123456789")
	var table32 *crc32.Table = crc32.IEEETable
	var table64 *crc64.Table = crc64.MakeTable(crc64.ISO)
	var h32 hash.Hash32 = crc32.NewIEEE()
	var h64 hash.Hash64 = crc64.New(table64)
	if len(table32) != 256 || len(table64) != 256 {
		t.Fatal("unexpected CRC table size")
	}
	for _, h := range []hash.Hash{h32, h64} {
		if n, err := h.Write(data); n != len(data) || err != nil {
			t.Fatalf("Write: %d, %v", n, err)
		}
	}
	if got := h32.Sum32(); got != 0xcbf43926 || got != crc32.Checksum(data, table32) {
		t.Fatalf("CRC-32 IEEE: %08x", got)
	}
	if got := h64.Sum64(); got != 0xb90956c775a41001 || got != crc64.Checksum(data, table64) {
		t.Fatalf("CRC-64 ISO: %016x", got)
	}
}
