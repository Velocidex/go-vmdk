package parser

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"
)

type offsetCaptureReader struct {
	data    []byte
	offsets []int64
}

func (r *offsetCaptureReader) ReadAt(p []byte, off int64) (int, error) {
	r.offsets = append(r.offsets, off)
	return bytes.NewReader(r.data).ReadAt(p, off)
}

func TestSparseExtentBoundsAndUnallocatedGrainAndWideGDE(t *testing.T) {
	const grainSize = int64(8 * SECTOR_SIZE)
	const gtCoverage = int64(512) * grainSize

	// Build a minimal backing image:
	// - Sector 0 (offset 0): header marker "KDMV" that must NOT be read for an unallocated grain.
	// - Grain directory at sector 1 (offset 512): GDE[0] = 2 (grain table at sector 2 = offset 1024).
	// - Grain table at sector 2 (offset 1024): GTE[0] = 0 (unallocated grain).
	img := make([]byte, 4*SECTOR_SIZE)
	copy(img[0:], "KDMV")
	binary.LittleEndian.PutUint32(img[SECTOR_SIZE:], 2)

	ext := &SparseExtent{
		reader:               bytes.NewReader(img),
		grain_size:           grainSize,
		grain_table_coverage: gtCoverage,
		gde_offset:           SECTOR_SIZE,
		total_size:           gtCoverage,
	}

	// 1. Negative / EOF offset returns (0, io.EOF).
	buf := make([]byte, 16)
	if n, err := ext.ReadAt(buf, -1); n != 0 || err != io.EOF {
		t.Fatalf("negative offset: got (%d, %v), want (0, io.EOF)", n, err)
	}
	if n, err := ext.ReadAt(buf, ext.total_size); n != 0 || err != io.EOF {
		t.Fatalf("offset at total_size: got (%d, %v), want (0, io.EOF)", n, err)
	}

	// 2. Unallocated grain (GTE == 0) must not read sector 0 ("KDMV").
	n, err := ext.ReadAt(buf, 0)
	if err != nil {
		t.Fatalf("unallocated grain err: %v", err)
	}
	if n != 0 || bytes.HasPrefix(buf, []byte("KDMV")) {
		t.Fatalf("unallocated grain leaked backing data: n=%d buf=%q", n, buf[:4])
	}

	// 3. Grain directory entry >= 0x800000 must not truncate uint32*512 past 4 GiB.
	highImg := make([]byte, 2*SECTOR_SIZE)
	const highGDE = uint32(0x00800001) // 0x00800001 * 512 = 0x100000200 (would wrap to 0x200 in uint32)
	binary.LittleEndian.PutUint32(highImg[SECTOR_SIZE:], highGDE)
	capReader := &offsetCaptureReader{data: highImg}
	highExt := &SparseExtent{
		reader:               capReader,
		grain_size:           grainSize,
		grain_table_coverage: gtCoverage,
		gde_offset:           SECTOR_SIZE,
		total_size:           gtCoverage,
	}
	_, _, _ = highExt.getGrainForOffset(0)
	wantGTOffset := int64(highGDE) * SECTOR_SIZE
	if len(capReader.offsets) < 2 || capReader.offsets[1] != wantGTOffset {
		t.Fatalf("grain table offset = %v, want %#x at index 1", capReader.offsets, wantGTOffset)
	}
}
