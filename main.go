// Command vac reports SQLite page usage and plans an incremental vacuum.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = "usage: vac [flags] <database>\n\nReport page counts before and after an incremental vacuum.\n"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vac", flag.ContinueOnError)
	fs.SetOutput(stderr)
	pages := fs.Int("pages", 200, "pages to reclaim per pass")
	asJSON := fs.Bool("json", false, "print the plan as json")
	sqlOut := fs.Bool("sql", false, "print the pragma statements only")
	fs.Usage = func() {
		fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	if *pages < 1 {
		fmt.Fprintln(stderr, "vac: --pages must be at least 1")
		return 2
	}

	hdr, err := ReadHeader(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "vac: %v\n", err)
		return 1
	}
	plan := BuildPlan(hdr, *pages)

	switch {
	case *sqlOut:
		WriteSQL(stdout, plan)
	case *asJSON:
		if err := WriteJSON(stdout, plan); err != nil {
			fmt.Fprintf(stderr, "vac: %v\n", err)
			return 1
		}
	default:
		WriteReport(stdout, plan)
	}
	return 0
}
