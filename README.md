# modaudit

Audits go.mod files for directives that quietly break reproducible builds:
unpinned requirements, local replace paths, and hidden exclusions. Built for
sweeping a fleet of RPC service modules before a release window.

## What it checks

- `require` lines without a version, or with a version that does not start with `v`
- `replace` directives, escalated to errors when the target is a local path
- `exclude` directives, kept as warnings because they hide published versions
- files with no `module` directive at all

## Usage

go run . --strict ./services/edge

Each finding prints as `path:line severity rule: detail`, followed by a
summary line with module, error, and warning counts.

## JSON output

Pass `--json` to feed the report into another tool. The shape is a list of
reports, one per scanned file:

[{"path":"./services/edge/go.mod","module":"rpc.local/edge","findings":[],"errors":0,"warnings":0}]

## Exit codes

- 0: no errors, and no warnings when `--strict` is set
- 1: errors found, or warnings under `--strict`
- 2: bad flags or an unreadable go.mod

## Caveats

Only single-line and parenthesised block forms are parsed. Comments and
`retract` blocks are skipped, and module paths are never resolved over the
network, so the auditor stays usable inside an air-gapped build.

## Tests

go test ./...
