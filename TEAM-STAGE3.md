# Stage 3 team split: specs generated from code

Same method as before: each person owns separate files, and the contracts are
agreed first so everyone can start on day one.

| # | Area | Files owned | Branch |
|---|---|---|---|
| 1 | Demo API core + users | `demo/go.mod`, `demo/cmd/api/main.go`, `demo/internal/api/api.go`, `users.go`, `api_test.go` | `feat/demo-api-users` |
| 2 | Spec-generation tooling | `scripts/gen-spec.sh`, `scripts/prepare-specs.sh`, `scripts/test-prepare-specs.sh`, `action.yml` | `feat/spec-generation` |
| 3 | Orders + named checks | `demo/internal/api/orders.go`, `orders_test.go`; `internal/report/markdown.go` (+test); `cmd/guardian/main.go`, `cmd_comment.go`, `cmd_comment_test.go` | `feat/orders-and-names` |
| 4 | Scenarios, end-to-end, workflows, docs | `demo/scenarios/*.patch`, `scripts/e2e-generate.sh`, `.github/workflows/*.yml`, `README.md`, `demo/README.md`, both `go.sum` files | `feat/scenarios-e2e` |

## Contracts (agree on these first)

```go
// Member 1: resource files plug in without editing api.go
func register(f func(huma.API))              // called from an init() in each resource file
func New(mux *http.ServeMux) huma.API
func SpecYAML() ([]byte, error)              // OpenAPI 3.0, deterministic output
// CLI: `go run ./cmd/api openapi` prints the spec to stdout
```

```text
# Member 2: scripts (exit 0 = ok, 2 = error, 3 = nothing to compare -> skip)
gen-spec.sh     <root> <workdir> <command> <out-file>
prepare-specs.sh   env: BASE_REF OUT_DIR WORKSPACE WORKING_DIRECTORY, and SPEC_PATH xor SPEC_COMMAND
                   writes $OUT_DIR/base.yaml and $OUT_DIR/pr.yaml
# Action inputs added: spec-command, working-directory, name
```

```go
// Member 3
func report.MarkerFor(name string) string          // "" -> the plain marker
func report.MarkdownFor(changes, name string) string
// CLI flag: guardian comment --name <name>
```

## Merge order

```text
1 (demo core, users) ──► 3 (orders, named checks) ──┐
                                                     ├─►  4 (scenarios, e2e, workflows, docs)
2 (spec tooling) ────────────────────────────────────┘
```

Member 2 is independent of everyone and can merge first. Member 3's orders file needs
Member 1's `register()`. Member 4 needs everything and finishes by running
`scripts/e2e-generate.sh`. Every step compiles and passes its tests.

## Suggested commits

**Member 1**
1. `feat(demo): Huma API skeleton with self-registering resources`
2. `feat(demo): users endpoints (list, get, create, delete)`
3. `feat(demo): openapi and serve commands`
4. `test(demo): users lifecycle, validation, deterministic OpenAPI 3.0 spec`

**Member 2**
1. `feat(scripts): gen-spec.sh runs a command and saves its stdout as the spec`
2. `feat(scripts): prepare-specs.sh builds base.yaml and pr.yaml in file or generate mode`
3. `feat(action): spec-command, working-directory and name inputs`
4. `test(scripts): cover every exit code (skip, failure, empty output, cleanup)`

**Member 3**
1. `feat(demo): orders endpoints (get, place)`
2. `test(demo): orders and their part of the spec`
3. `feat(report): per-check markers so several checks keep separate comments`
4. `feat(cli): guardian comment --name`
5. `test: markers cannot collide or break out of the HTML comment`

**Member 4**
1. `feat(demo): scenario patches (remove field, required field, type change, remove endpoint, safe add)`
2. `ci: workflow that generates the demo API's spec on base and PR`
3. `test: end-to-end rehearsal across every scenario, plus the PR-comment flow`
4. `docs: Stage 3 README and demo README; commit go.sum files`

## Rules of thumb

- Only edit files you own. `demo/internal/api/` is split by resource on purpose.
- The scenario patches (Member 4) depend on the exact text of `users.go` and
  `orders.go`. If you change those files, run `scripts/e2e-generate.sh`. A stale
  patch fails loudly, which is the point.
- Before pushing: `gofmt -l .`, `go vet ./...`, `go test ./...` (and again inside `demo/`).
- Member 4: open a real PR on GitHub early and watch the `demo-api` check; it is the
  one thing we could not test offline.
