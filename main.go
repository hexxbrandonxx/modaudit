// Command modaudit audits go.mod files for replace directives, unpinned
// requirements, and other directives that hurt reproducible builds.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/hexxbrandonxx/modaudit/audit"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("modaudit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	strict := fs.Bool("strict", false, "fail when warnings are present")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: modaudit [flags] [dir-or-go.mod ...]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	targets := fs.Args()
	if len(targets) == 0 {
		targets = []string{"."}
	}
	reports, err := audit.Collect(targets)
	if err != nil {
		fmt.Fprintln(stderr, "modaudit:", err)
		return 2
	}
	if *asJSON {
		err = audit.WriteJSON(stdout, reports)
	} else {
		err = audit.WriteText(stdout, reports)
	}
	if err != nil {
		fmt.Fprintln(stderr, "modaudit:", err)
		return 2
	}
	return audit.ExitCode(reports, *strict)
}
