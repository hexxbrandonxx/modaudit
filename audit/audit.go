// Package audit inspects go.mod files for directives that commonly break
// reproducible builds: unpinned requirements, local replace paths, and
// missing module declarations.
package audit

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Severity ranks how much attention a finding deserves.
type Severity string

const (
	SeverityError Severity = "error"
	SeverityWarn  Severity = "warn"
)

// Finding is one problem discovered while scanning a go.mod file.
type Finding struct {
	Line     int      `json:"line"`
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Module   string   `json:"module,omitempty"`
	Detail   string   `json:"detail"`
}

// Report collects findings for a single module file.
type Report struct {
	Path     string    `json:"path"`
	Module   string    `json:"module"`
	Findings []Finding `json:"findings"`
	Errors   int       `json:"errors"`
	Warnings int       `json:"warnings"`
}

// Add appends findings and keeps the severity counters in sync.
func (r *Report) Add(findings ...Finding) {
	for _, finding := range findings {
		switch finding.Severity {
		case SeverityError:
			r.Errors++
		case SeverityWarn:
			r.Warnings++
		}
		r.Findings = append(r.Findings, finding)
	}
}

// Scan reads a go.mod stream and returns every finding it can prove without
// touching the network or the module cache.
func Scan(path string, r io.Reader) (Report, error) {
	report := Report{Path: path, Findings: []Finding{}}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	block := ""
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "//") {
			continue
		}
		if block != "" {
			if text == ")" {
				block = ""
				continue
			}
			report.Add(inspectDirective(block, text, line)...)
			continue
		}
		keyword, rest := splitDirective(text)
		switch keyword {
		case "module":
			report.Module = strings.Trim(rest, "\"")
		case "require", "replace", "exclude":
			if rest == "(" {
				block = keyword
				continue
			}
			report.Add(inspectDirective(keyword, rest, line)...)
		}
	}
	if err := scanner.Err(); err != nil {
		return Report{}, err
	}
	if report.Module == "" {
		report.Add(Finding{
			Line:     1,
			Rule:     "missing-module",
			Severity: SeverityError,
			Detail:   "file has no module directive",
		})
	}
	return report, nil
}

// Collect scans every go.mod reachable from the given targets. A target may be
// a directory that contains go.mod or a go.mod file itself.
func Collect(targets []string) ([]Report, error) {
	reports := make([]Report, 0, len(targets))
	for _, target := range targets {
		path := target
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if info.IsDir() {
			path = filepath.Join(path, "go.mod")
		}
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		report, err := Scan(path, file)
		file.Close()
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, nil
}

func splitDirective(text string) (string, string) {
	if idx := strings.IndexAny(text, " \t"); idx >= 0 {
		return text[:idx], strings.TrimSpace(text[idx+1:])
	}
	return text, ""
}

func inspectDirective(keyword, rest string, line int) []Finding {
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return nil
	}
	switch keyword {
	case "replace":
		finding := Finding{
			Line:     line,
			Rule:     "replace-directive",
			Severity: SeverityWarn,
			Module:   fields[0],
			Detail:   "replace directive rewrites a module source",
		}
		if isLocalPath(fields[len(fields)-1]) {
			finding.Severity = SeverityError
			finding.Rule = "replace-local-path"
			finding.Detail = "replace target resolves outside the module cache"
		}
		return []Finding{finding}
	case "require":
		if len(fields) < 2 {
			return []Finding{{
				Line:     line,
				Rule:     "missing-version",
				Severity: SeverityError,
				Module:   fields[0],
				Detail:   "require entry has no version",
			}}
		}
		if !strings.HasPrefix(fields[1], "v") {
			return []Finding{{
				Line:     line,
				Rule:     "unversioned-require",
				Severity: SeverityError,
				Module:   fields[0],
				Detail:   "version does not start with v",
			}}
		}
	case "exclude":
		return []Finding{{
			Line:     line,
			Rule:     "exclude-directive",
			Severity: SeverityWarn,
			Module:   fields[0],
			Detail:   "exclude directive hides a published version",
		}}
	}
	return nil
}

func isLocalPath(value string) bool {
	switch value {
	case ".", "..":
		return true
	}
	return strings.HasPrefix(value, "./") || strings.HasPrefix(value, "../")
}
