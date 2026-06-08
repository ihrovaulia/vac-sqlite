package main

import (
	"encoding/json"
	"fmt"
	"io"
)

// WriteReport prints a human readable summary of the plan.
func WriteReport(w io.Writer, p Plan) {
	fmt.Fprintf(w, "page size    %d\n", p.PageSize)
	fmt.Fprintf(w, "pages before %d\n", p.PageCount)
	fmt.Fprintf(w, "freelist     %d\n", p.FreelistPages)
	fmt.Fprintf(w, "reclaimable  %d\n", p.Reclaimable)
	fmt.Fprintf(w, "pages after  %d\n", p.PagesAfter)
	fmt.Fprintf(w, "passes       %d x %d pages\n", p.Passes, p.Requested)
	fmt.Fprintf(w, "bytes freed  %d\n", p.BytesFreed)
}

// WriteSQL prints the pragma statements needed to run the plan.
func WriteSQL(w io.Writer, p Plan) {
	if p.Passes == 0 {
		fmt.Fprintln(w, "-- freelist is empty, nothing to reclaim")
		return
	}
	for i := 0; i < p.Passes; i++ {
		fmt.Fprintf(w, "PRAGMA incremental_vacuum(%d);\n", p.Requested)
	}
	fmt.Fprintln(w, "PRAGMA page_count;")
}

// WriteJSON encodes the plan for scripts.
func WriteJSON(w io.Writer, p Plan) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(p)
}
