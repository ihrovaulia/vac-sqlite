package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func buildHeader(pageSize, pageCount, freelist int) []byte {
	buf := make([]byte, headerSize)
	copy(buf, magic)
	raw := pageSize
	if pageSize == 65536 {
		raw = 1
	}
	binary.BigEndian.PutUint16(buf[pageSizeOffset:], uint16(raw))
	binary.BigEndian.PutUint32(buf[pageCountOffset:], uint32(pageCount))
	binary.BigEndian.PutUint32(buf[freelistOffset:], uint32(freelist))
	return buf
}

func TestParseHeader(t *testing.T) {
	tests := []struct {
		name string
		buf  []byte
		want Header
		err  error
	}{
		{name: "four k pages", buf: buildHeader(4096, 120, 18), want: Header{PageSize: 4096, PageCount: 120, FreelistPages: 18}},
		{name: "sixty four k pages", buf: buildHeader(65536, 9, 0), want: Header{PageSize: 65536, PageCount: 9, FreelistPages: 0}},
		{name: "truncated header", buf: buildHeader(4096, 4, 0)[:64], err: ErrNotSQLite},
		{name: "foreign file", buf: bytes.Repeat([]byte("x"), headerSize), err: ErrNotSQLite},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseHeader(tc.buf)
			if tc.err != nil {
				if !errors.Is(err, tc.err) {
					t.Fatalf("err = %v, want %v", err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("header = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestParseHeaderRejectsBadPageSize(t *testing.T) {
	buf := buildHeader(4096, 10, 0)
	binary.BigEndian.PutUint16(buf[pageSizeOffset:], 1000)
	if _, err := ParseHeader(buf); !errors.Is(err, ErrNotSQLite) {
		t.Fatalf("err = %v, want ErrNotSQLite", err)
	}
}

func TestReadHeaderFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	data := append(buildHeader(8192, 64, 7), bytes.Repeat([]byte{0}, 32)...)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	got, err := ReadHeader(path)
	if err != nil {
		t.Fatalf("read header: %v", err)
	}
	want := Header{PageSize: 8192, PageCount: 64, FreelistPages: 7}
	if got != want {
		t.Fatalf("header = %+v, want %+v", got, want)
	}
}

func TestBuildPlan(t *testing.T) {
	tests := []struct {
		name      string
		header    Header
		requested int
		passes    int
		after     int
		freed     int64
	}{
		{name: "empty freelist", header: Header{PageSize: 4096, PageCount: 50, FreelistPages: 0}, requested: 200, passes: 0, after: 50, freed: 0},
		{name: "single pass", header: Header{PageSize: 4096, PageCount: 500, FreelistPages: 120}, requested: 200, passes: 1, after: 380, freed: 491520},
		{name: "three passes", header: Header{PageSize: 4096, PageCount: 900, FreelistPages: 450}, requested: 200, passes: 3, after: 450, freed: 1843200},
		{name: "zero requested clamps to one", header: Header{PageSize: 1024, PageCount: 20, FreelistPages: 5}, requested: 0, passes: 5, after: 15, freed: 5120},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildPlan(tc.header, tc.requested)
			if got.Passes != tc.passes {
				t.Fatalf("passes = %d, want %d", got.Passes, tc.passes)
			}
			if got.PagesAfter != tc.after {
				t.Fatalf("pages after = %d, want %d", got.PagesAfter, tc.after)
			}
			if got.BytesFreed != tc.freed {
				t.Fatalf("bytes freed = %d, want %d", got.BytesFreed, tc.freed)
			}
			if got.Requested < 1 {
				t.Fatalf("requested = %d, want at least 1", got.Requested)
			}
		})
	}
}
