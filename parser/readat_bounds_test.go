package parser

import (
	"bytes"
	"testing"
)

func TestVMDKContextReadAtAcrossEOFAndMissingExtent(t *testing.T) {
	ctx := &VMDKContext{
		total_size: 10,
		extents: []Extent{
			&FlatExtent{
				header:     &FlatExtentHeader{},
				reader:     bytes.NewReader([]byte("012345")),
				offset:     0,
				total_size: 6,
			},
		},
	}

	buf := make([]byte, 16)
	n, err := ctx.ReadAt(buf, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 8 {
		t.Fatalf("expected 8 bytes up to total_size, got %d", n)
	}
	if string(buf[:4]) != "2345" {
		t.Fatalf("expected preserved prefix %q before missing extent, got %q", "2345", string(buf[:4]))
	}
	for idx := 4; idx < 8; idx++ {
		if buf[idx] != 0 {
			t.Fatalf("expected zero-padded missing extent at %d, got %d", idx, buf[idx])
		}
	}
}
