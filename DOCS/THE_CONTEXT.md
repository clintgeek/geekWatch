# geekWatch Context Document

*This document serves as a living notepad for the `geekWatch` project. It captures decisions, current state, known issues, and immediately relevant information for the active development session.*

## Current Status
- Project fully implemented (Phases 1-6).
- Go-based observability agent `geekWatch` is functional with log tailing, health probing, WebSocket streaming, and a Terminal UI dashboard.
- Successfully managed <15MB memory footprint target by using efficient string matching and Go's lightweight concurrency.

## Active Focus
- **Next Step:** Project Handoff. Ready for the user to run `go build` or use the provided binary.

## Key Decisions & Constraints
- **Concurrency Model:** Fan-in model (Watchers -> Hub -> Processors).
- **String Matching:** Favor fast string searching (`strings.Contains`) over Regex for log level matching to respect the <15MB memory ceiling.
- **Log Rotation:** The Tail implementation MUST handle file descriptor changes to survive log rotation seamlessly.

## Known Issues / Blockers
- None at this time.

## Scratchpad / Notes
*(Add temporary notes, CLI commands, or snippets here during development)*
- Example Tail library to evaluate: `github.com/nxadm/tail`
