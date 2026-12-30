# CLAUDE.md

## What this repo is

- Go **library** of Yokai-aware shared code, imported by `promy-*` services. No binary, no HTTP server, no database (`fxgomysqlserver` is an in-memory test double).
- Module: `github.com/tclavelloux/promy-go-kit`.
- Scope: code that depends on Yokai or fx and is needed by two or more services. Framework-free shared code goes to `promy-event-bus`.

## Commands

```bash
make test             # race suite
make check-coverage   # coverage gate (pre-push hook, same as CI)
make lint             # golangci-lint
make vuln             # govulncheck
go test -run TestModule_ExportsSpansOverHTTPWithHeaders -v ./fxotlphttp/...
go test -tags=gms_pure_go -v ./fxgomysqlserver/...
```

## Rules

- Load the `yokai-go` skill before writing Go; follow `~/.claude/rules/yokai-go-*.md`.
- Shared modules decorating Yokai dependencies are root-level `fx.Options`, never `fx.Module`: fx scopes decorators to their declaring module.
- Never fail service boot from telemetry code: log a warning and degrade.
- `fxotlphttp` reads only the standard `OTEL_EXPORTER_OTLP_*` variables. No sink-specific code or endpoint (decision: promy-steering#16).
- `echoauth` middlewares fail closed: strict by default; use the optional variant only where downstream authorization fails closed.
- fx module tests start a real fx app with `fxconfig`, `fxlog` and `fxtrace`; config lives in `<package>/testdata/`. `echoauth` tests drive Echo contexts directly.
- `fxgomysqlserver` is for tests only. Start every `.go` file in it with `//go:build gms_pure_go`, and never import it from an untagged package.
- `fxgomysqlserver` keeps the module name, exported symbols and `modules.gomysqlserver.*` keys of the yokai-contrib module it was ported from, and its `LICENSE` file.
- `.github/workflows/` and `.github/dependabot.yml` are governed by `promy-github-workflows`: never edit them here.
