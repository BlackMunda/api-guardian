# Team split

Four people, four branches. Each person owns a set of files, so nobody edits
the same file and merge conflicts should be rare.

| # | Member area | Files owned | Branch |
|---|---|---|---|
| 1 | Model, loader, project setup | `go.mod`, `.gitignore`, `README.md`, `TEAM.md`, `internal/diff/change.go`, `internal/diff/types.go`, `internal/diff/helpers.go` (+test), `internal/loader/` (+test) | `feat/model-loader` |
| 2 | Schemas, paths, parameters | `internal/diff/schema.go` (+test), `internal/diff/path.go`, `internal/diff/params.go` (+test) | `feat/schema-params` |
| 3 | Request/response bodies, `Compare` | `internal/diff/fields.go` (+test), `internal/diff/body.go`, `internal/diff/diff.go` | `feat/bodies-compare` |
| 4 | Rules, report, CLI, end-to-end tests | `internal/rules/`, `internal/report/`, `internal/check/`, `cmd/guardian/`, `testdata/` | `feat/rules-report-cli` |

## Merge order (every step compiles and passes tests)

```text
1 (model, loader)  ->  2 (schema, params)  ->  3 (bodies, Compare)  ->  4 (rules, CLI, e2e)
```

Everyone can start coding on day one. The shared contract is already fixed:
the `Change` / `Kind` types in `change.go` and the internal types in
`types.go`. Merge into `main` in the order above (2 needs 1, 3 needs 2, 4 needs 3).
Rebase onto `main` before opening your PR.

## Suggested commits

**Member 1**
1. `chore: initialise Go module and project README`
2. `feat(diff): add Change model, Kind and Severity`
3. `feat(diff): add shared types and helpers (jsonMedia, sortedKeys)`
4. `feat(loader): load and validate OpenAPI files with kin-openapi`
5. `test: cover loader and helpers`

**Member 2**
1. `feat(diff): flatten schemas into field paths ($ref, allOf, arrays, recursion)`
2. `feat(diff): normalize path templates so {id} == {userId}`
3. `feat(diff): compare path/query/header parameters`
4. `test: cover schema flattening and parameter collection`

**Member 3**
1. `feat(diff): compare fields with request/response direction awareness`
2. `feat(diff): compare request bodies and 2xx responses`
3. `feat(diff): Compare() matches endpoints and assembles changes`
4. `test: cover field-direction rules`

**Member 4**
1. `feat(rules): breaking/safe policy table, fail-closed default`
2. `feat(report): text and JSON output`
3. `feat(check): wire loader -> diff -> rules`
4. `feat(cli): guardian diff command with exit codes`
5. `test: end-to-end cases in testdata/ and CLI exit codes`

## Git commands (each member)

```bash
git checkout -b feat/<your-branch>
# ... work, then commit in small steps using the messages above ...
git add <your files>
git commit -m "feat(diff): ..."
git fetch origin && git rebase origin/main
git push -u origin feat/<your-branch>      # then open a Pull Request
```

First setup (Member 1 only, once): `git init`, add the remote, push an empty
`main`, and then everyone clones it.

## Rules of thumb

- Only edit files you own. Need a change elsewhere? Ask the owner or open an issue.
- `types.go` and `change.go` are shared contracts: change them only by agreement.
- Before pushing: `gofmt -l .` (no output), `go vet ./...`, `go test ./...`.
