# Changelog

## [1.0.0] - 2026-05-13

### Added

- 5 rule files: `go-core` (always-on, modern idioms 1.22-1.24), `go-anti-patterns` (always-on, 20 LLM mistakes), `go-errors` (`.go` glob), `go-concurrency` (`.go` glob), `go-testing` (agent-requested)
- `/go-new-service` skill: scaffold HTTP service with graceful shutdown, slog, 1.22+ mux
- `/go-error-wrap` skill: convert `%v` to `%w`, `==` to `errors.Is`, type assertions to `errors.As`
- `/go-validate` skill: grep-based audit for the 20 tracked anti-patterns
- `/go-modernize` skill: migrate older code to 1.22+ idioms
- `go-reviewer` subagent: severity-grouped review (critical / warnings / suggestions)
- Test fixtures: deliberately broken `anti-pattern-sample/` and clean, compiling, vetted, race-tested `correct-sample/`
- Plugin validation script and CI workflow
