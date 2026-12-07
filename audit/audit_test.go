package audit

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const sampleMod = `module rpc.local/edge

go 1.22

require (
	github.com/gorilla/mux
	github.com/hashicorp/go-retryablehttp v0.7.7
)

replace github.com/gorilla/mux => ./vendor/mux
`

func scanString(t *testing.T, text string) Report {
	t.Helper()
	report, err := Scan("go.mod", strings.NewReader(text))
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	return report
}

func hasRule(report Report, rule string) bool {
	for _, finding := range report.Findings {
		if finding.Rule == rule {
			return true
		}
	}
	return false
}

func TestScanFlagsMissingVersion(t *testing.T) {
	report := scanString(t, sampleMod)
	if report.Module != "rpc.local/edge" {
		t.Fatalf("module = %q", report.Module)
	}
	if !hasRule(report, "missing-version") {
		t.Fatalf("missing-version not reported: %+v", report.Findings)
	}
	if !hasRule(report, "replace-local-path") {
		t.Fatalf("replace-local-path not reported: %+v", report.Findings)
	}
	if report.Errors < 2 {
		t.Fatalf("errors = %d, want at least 2", report.Errors)
	}
}

func TestScanAcceptsCleanModule(t *testing.T) {
	clean := "module rpc.local/edge\n\ngo 1.22\n\nrequire github.com/hashicorp/go-retryablehttp v0.7.7\n"
	report := scanString(t, clean)
	if len(report.Findings) != 0 {
		t.Fatalf("unexpected findings: %+v", report.Findings)
	}
}

func TestScanReportsMissingModule(t *testing.T) {
	report := scanString(t, "go 1.22\n")
	if !hasRule(report, "missing-module") {
		t.Fatalf("missing-module not reported: %+v", report.Findings)
	}
}

func TestWriteJSONRoundTrip(t *testing.T) {
	report := scanString(t, sampleMod)
	var buf bytes.Buffer
	if err := WriteJSON(&buf, []Report{report}); err != nil {
		t.Fatalf("write json: %v", err)
	}
	var decoded []Report
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if len(decoded) != 1 {
		t.Fatalf("reports = %d, want 1", len(decoded))
	}
	if decoded[0].Errors != report.Errors || decoded[0].Warnings != report.Warnings {
		t.Fatalf("counts drifted: %+v", decoded[0])
	}
}

func TestExitCodeLenient(t *testing.T) {
	warnOnly := []Report{{Path: "go.mod", Warnings: 1, Findings: []Finding{{Rule: "replace-directive", Severity: SeverityWarn}}}}
	if got := ExitCode(warnOnly, false); got != 0 {
		t.Fatalf("exit = %d, want 0", got)
	}
}
