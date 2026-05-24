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

// Plan describes what an incremental vacuum would reclaim.
type Plan struct {
	PageSize      int   `json:"page_size"`
	PageCount     int   `json:"page_count"`
	FreelistPages int   `json:"freelist_pages"`
	Requested     int   `json:"requested_pages"`
	Reclaimable   int   `json:"reclaimable_pages"`
	PagesAfter    int   `json:"pages_after"`
	Passes        int   `json:"passes"`
	BytesFreed    int64 `json:"bytes_freed"`
}

// BuildPlan caps the freelist at the page count and sizes the passes.
func BuildPlan(h Header, requested int) Plan {
	if requested < 1 {
		requested = 1
	}
	reclaimable := h.FreelistPages
	if reclaimable > h.PageCount {
		reclaimable = h.PageCount
	}
	passes := 0
	if reclaimable > 0 {
		passes = (reclaimable + requested - 1) / requested
	}
	return Plan{
		PageSize:      h.PageSize,
		PageCount:     h.PageCount,
		FreelistPages: h.FreelistPages,
		Requested:     requested,
		Reclaimable:   reclaimable,
		PagesAfter:    h.PageCount - reclaimable,
		Passes:        passes,
		BytesFreed:    int64(reclaimable) * int64(h.PageSize),
	}
}
