package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	headerSize      = 100
	pageSizeOffset  = 16
	pageCountOffset = 28
	freelistOffset  = 36
	magic           = "SQLite format 3\x00"
)

// ErrNotSQLite reports a file whose header does not look like SQLite 3.
var ErrNotSQLite = errors.New("not a sqlite 3 database")

// Header is the slice of the database header the planner needs.
type Header struct {
	PageSize      int
	PageCount     int
	FreelistPages int
}

// ReadHeader opens path and parses the first 100 bytes of the database.
func ReadHeader(path string) (Header, error) {
	f, err := os.Open(path)
	if err != nil {
		return Header{}, err
	}
	defer f.Close()

	buf := make([]byte, headerSize)
	if _, err := io.ReadFull(f, buf); err != nil {
		return Header{}, fmt.Errorf("read %s: %w", path, err)
	}
	return ParseHeader(buf)
}

// ParseHeader decodes page size, page count, and freelist depth.
func ParseHeader(buf []byte) (Header, error) {
	if len(buf) < headerSize {
		return Header{}, fmt.Errorf("%w: header needs %d bytes, got %d", ErrNotSQLite, headerSize, len(buf))
	}
	if string(buf[:len(magic)]) != magic {
		return Header{}, ErrNotSQLite
	}
	size := int(binary.BigEndian.Uint16(buf[pageSizeOffset:]))
	if size == 1 {
		size = 65536
	}
	if size < 512 || size&(size-1) != 0 {
		return Header{}, fmt.Errorf("%w: page size %d", ErrNotSQLite, size)
	}
	return Header{
		PageSize:      size,
		PageCount:     int(binary.BigEndian.Uint32(buf[pageCountOffset:])),
		FreelistPages: int(binary.BigEndian.Uint32(buf[freelistOffset:])),
	}, nil
}
