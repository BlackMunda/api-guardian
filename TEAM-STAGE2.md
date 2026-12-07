# Stage 2 team split: GitHub Action + PR comment

Same approach as Stage 1: each person owns separate files, and the shared
contracts below are agreed up front so everyone can start on day one.

| # | Area | Files owned | Branch |
|---|---|---|---|
| 1 | Comment renderer + base-spec script | `internal/report/markdown.go` (+test), `scripts/base-spec.sh`, `scripts/test-base-spec.sh` | `feat/pr-comment-markdown` |
| 2 | GitHub client | `internal/github/client.go` (+test), `env.go` (+test), `summary.go` | `feat/github-client` |
| 3 | CLI `comment` command | `cmd/guardian/main.go`, `cmd_diff.go`, `cmd_comment.go`, `cmd_comment_test.go`, `main_test.go` | `feat/cli-comment` |
| 4 | Action packaging, docs, end-to-end | `action.yml`, `.github/workflows/guardian.yml`, `api/openapi.yaml`, `scripts/e2e-local.sh`, `scripts/e2e/`, `README.md`, `go.sum` | `feat/action-packaging` |

## Contracts (agree on these first)

```go
// Member 1
const report.Marker = "<!-- guardian-report -->"
func report.Markdown(changes []diff.Change) string

// Member 2
type github.Target struct{ Owner, Repo string; PR int }
type github.Client struct{ BaseURL, Token string; HTTP *http.Client }
func github.NewClient(token string) *github.Client
func (c *Client) UpsertComment(ctx, t Target, marker, body string) (action string, err error) // "created" | "updated"
func github.IsPermissionError(err error) bool
func github.TargetFromEnv(getenv func(string) string, readFile func(string) ([]byte, error)) (Target, error)
func github.ParseRepo(s string) (owner, name string, err error)
func github.WriteStepSummary(getenv func(string) string, markdown string) error
```

```text
# Member 1: base-spec.sh <git-ref> <spec-path> <output-file>
# exit 0 = written, 2 = bad ref/usage, 3 = spec absent at that ref (skip)
```

## Merge order

```text
1 (renderer, script) ┐
                     ├─►  3 (CLI)  ─►  4 (Action, docs, e2e)
2 (GitHub client)    ┘
```

Members 1 and 2 are independent and can merge in any order. Member 3 needs both.
Member 4 needs everything, and ends by running `scripts/e2e-local.sh`.
Every step compiles and passes tests.

## Suggested commits

**Member 1**
1. `feat(report): render PR comment as Markdown with hidden marker`
2. `feat(report): collapse safe changes, escape cells, truncate long reports`
3. `feat(scripts): extract the base branch's spec with git show`
4. `test: markdown renderer and base-spec script`

**Member 2**
1. `feat(github): REST client with typed API errors`
2. `feat(github): upsert one comment per PR using a marker, with pagination`
3. `feat(github): detect repo and PR number from the Actions environment`
4. `feat(github): write the report to the job summary`
5. `test: client against a fake server; env and summary`

**Member 3**
1. `refactor(cli): one file per command`
2. `feat(cli): diff --format markdown`
3. `feat(cli): guardian comment (post or update, --dry-run, exit codes)`
4. `test(cli): comment flow, permission errors, env-based setup`

**Member 4**
1. `feat(action): composite action that builds and runs Guardian`
2. `ci: example workflow using the action`
3. `feat(demo): sample api/openapi.yaml`
4. `test: local end-to-end rehearsal with a fake GitHub API`
5. `docs: Stage 2 usage, demo steps, caveats; commit go.sum`

## Rules of thumb

- Only edit files you own; ask the owner for changes elsewhere.
- Before pushing: `gofmt -l .` (no output), `go vet ./...`, `go test ./...`.
- Member 4: the first real test is opening a PR on the actual GitHub repo.
  Do it early, because it is the one thing we could not test offline.
