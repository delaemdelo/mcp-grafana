# Agent guidance

Go server and tools live at the root. `ui/mcp-apps` uses React, Vitest, and Testing Library.
`ui/panel-viewer` has a separate build and no dedicated test script.

## Read only when needed

- Server setup, build, or existing tests: "Prerequisites", "Building", "Testing", or "Linting" in DEVELOPING.md.
- Existing frontend tests or UI source changes: "Frontend validation" in contribute/testing.md.
  UI bundles are committed for Go embedding and must be rebuilt after UI source changes.
- Reviewing a PR that changes `ui/mcp-apps` source: "Reviewing MCP App changes" in contribute/testing.md.
  Approval needs browser evidence of the changed behavior: relevant Playwright results or a run of the App.
- Writing or reviewing frontend tests: "Frontend test conventions" in contribute/testing.md.
- Visualization tests: "Visualization adapter" in contribute/testing.md.
- New tools or tool name/shape changes: "New tools need an issue first" and "The three tiers" in CONTRIBUTING.md.
- Tool catalog or schema changes: "Conventions that CI enforces" in CONTRIBUTING.md for gates, RBAC, and schema rules.
- Tool descriptions or schema growth: "Measuring the token cost" in CONTRIBUTING.md.
- Before copying or re-implementing Grafana behavior: "Check for an existing solution before re-implementing Grafana behavior" in CONTRIBUTING.md.
- Signing error: [Signed commits](CONTRIBUTING.md#signed-commits). Never disable signing.

## Git

- Sign every commit with the contributor's configured identity.
- Get explicit approval before `git push` and before rewriting published history.
  A request to open a PR does not authorize a push.
- Ordinary contributions do not edit CHANGELOG.md. Release preparation is a separate workflow.
- Report skipped or unavailable checks. Cloud checks require credentials.

## DelaemDelo fork (dd)

This repository is the DelaemDelo fork of grafana/mcp-grafana. Fork-specific
rules, on top of everything above:

- Binary versions carry a `.dd` suffix (appended in `mcpgrafana.go Version()`).
  Keep it when touching version code; `TestVersionOutput` in
  `cmd/mcp-grafana/main_test.go` asserts it.
- Fork tools live in the `dd/` package and are registered in
  `cmd/mcp-grafana/main.go` (`newServer`), outside the upstream tool catalog
  (`tools/catalog.go`). Do not move them into the catalog: upstream CI
  requires an issue for catalog changes and we want conflict-free merges.
- `dd/USAGE.md` is embedded into the `get_usage_guide` tool. If you change
  tool behaviour or add a dd tool, update that file in the same commit.
- Upstream `AGENTS.md` content above is contributor guidance from
  grafana/mcp-grafana and is kept as-is to minimize merge conflicts; fork
  additions live only in this section at the end of the file.
- Sync routine: `git fetch upstream && git merge upstream/main`, then
  `go test ./cmd/mcp-grafana/` and rebuild `./cmd/mcp-grafana`.

## DelaemDelo fork: CI discipline

Every push to this fork triggers CI (GitHub Actions). Rules:

1. After pushing, **check the CI status immediately**. Do not report a
   change as done until workflows are green.
2. A green local run is necessary but not sufficient: linters in CI see
   what local pytest/go test silently pass (e.g. shadowed duplicate test
   definitions).
3. If CI fails: fix, push, wait for CI again. Never leave main red.
