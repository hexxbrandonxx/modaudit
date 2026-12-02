package audit

import (
	"encoding/json"
	"fmt"
	"io"
)

// Totals sums error and warning counts across reports.
func Totals(reports []Report) (errors, warnings int) {
	for _, report := range reports {
		errors += report.Errors
		warnings += report.Warnings
	}
	return errors, warnings
}

// ExitCode maps the report set to a process exit status. Strict mode fails on
// warnings as well as errors.
func ExitCode(reports []Report, strict bool) int {
	errors, warnings := Totals(reports)
	if errors > 0 {
		return 1
	}
	if strict && warnings > 0 {
		return 1
	}
	return 0
}

// WriteJSON renders the reports as indented JSON.
func WriteJSON(w io.Writer, reports []Report) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(reports)
}

// WriteText renders one line per finding plus a closing summary line.
func WriteText(w io.Writer, reports []Report) error {
	for _, report := range reports {
		for _, finding := range report.Findings {
			_, err := fmt.Fprintf(w, "%s:%d %s %s: %s\n", report.Path, finding.Line, finding.Severity, finding.Rule, finding.Detail)
			if err != nil {
				return err
			}
		}
	}
	errors, warnings := Totals(reports)
	_, err := fmt.Fprintf(w, "%d module files, %d errors, %d warnings\n", len(reports), errors, warnings)
	return err
}
