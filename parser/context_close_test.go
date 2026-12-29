package parser

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestGetVMDKContextClosesExtentsOnErrorAndRejectsNegativeSize(t *testing.T) {
	t.Run("closes current extent on invalid sparse header", func(t *testing.T) {
		closed := 0
		desc := "# Extent description\nRW 16 SPARSE \"bad.vmdk\"\n"
		_, err := GetVMDKContext(bytes.NewReader([]byte(desc)), len(desc),
			func(name string) (io.ReaderAt, func(), error) {
				return bytes.NewReader(make([]byte, 128)), func() { closed++ }, nil
			})
		if err == nil {
			t.Fatal("expected error for invalid sparse header")
		}
		if closed != 1 {
			t.Fatalf("expected 1 closer call, got %d", closed)
		}
	})

	t.Run("closes current extent on unsupported extent type", func(t *testing.T) {
		closed := 0
		desc := "# Extent description\nRW 16 UNKNOWN \"other.vmdk\"\n"
		_, err := GetVMDKContext(bytes.NewReader([]byte(desc)), len(desc),
			func(name string) (io.ReaderAt, func(), error) {
				return bytes.NewReader(nil), func() { closed++ }, nil
			})
		if err == nil {
			t.Fatal("expected error for unsupported extent type")
		}
		if closed != 1 {
			t.Fatalf("expected 1 closer call, got %d", closed)
		}
	})

	t.Run("closes earlier extents when later extent fails to open", func(t *testing.T) {
		closed := 0
		desc := "# Extent description\nRW 16 FLAT \"one.vmdk\" 0\nRW 16 FLAT \"missing.vmdk\" 0\n"
		_, err := GetVMDKContext(bytes.NewReader([]byte(desc)), len(desc),
			func(name string) (io.ReaderAt, func(), error) {
				if name == "missing.vmdk" {
					return nil, nil, errors.New("not found")
				}
				return bytes.NewReader(make([]byte, 16*SECTOR_SIZE)), func() { closed++ }, nil
			})
		if err == nil {
			t.Fatal("expected error when second extent fails to open")
		}
		if closed != 1 {
			t.Fatalf("expected earlier extent to be closed once, got %d", closed)
		}
	})

	t.Run("rejects negative descriptor size", func(t *testing.T) {
		_, err := GetVMDKContext(bytes.NewReader(nil), -1,
			func(name string) (io.ReaderAt, func(), error) {
				return nil, nil, errors.New("unexpected open")
			})
		if err == nil {
			t.Fatal("expected error for negative size")
		}
	})
}
