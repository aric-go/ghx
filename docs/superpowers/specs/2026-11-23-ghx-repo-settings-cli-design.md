# GHX Repo Settings CLI — Design

Date: 2026-11-23
Scope: Implement ghx v1 — five repo-scoped commands layered on `gh`, idempotent and previewable. No batch, no declarative config, no local state.

## Goals

1. One command per common repo setting: `status`, `visibility`, `pages`, `topics`, `doctor`.
2. Idempotent writes: desired == current prints `already <state>`, exits 0, sends no request.
3. Previewable: every write supports `--dry-run`, printing `METHOD /path` + body, zero network.
4. Single source of truth is GitHub's live state; ghx stores nothing locally.

## Non-Goals

- No multi-repo / batch (`--repos`, glob expansion).
- No `ghx.yaml`, no `diff` / `apply` / drift detection.
- No GitHub SDK, no direct HTTP client — everything routes through the `gh` binary so auth and Enterprise hosts keep working.
- No CI workflow; validation stays local.
- No generic `get` / `set <field>` field dispatcher.

## Command Surface

| Command | Alias | Args / Flags | Reads | Writes |
|---|---|---|---|---|
| `ghx status` | `st` | `-o text\|json` | repo, pages, actions | none |
| `ghx visibility` | `vis` | `[public\|private\|internal]`, `-D` | repo settings | `gh repo edit` |
| `ghx pages` | `pg` | `[enable\|disable\|status]`, `-b branch`, `-p path`, `-t legacy\|workflow`, `-D` | pages | POST/DELETE pages |
| `ghx topics` | `tp` | `[list\|add\|rm]`, `-D` | topics | PUT topics |
| `ghx doctor` | `doc` | — | gh version, auth, origin, rate limit | none |

Global persistent flags on root: `-D, --dry-run`, `-o, --output text|json`.

## Design

### 1. Repo resolution — `internal/repo`

```go
type Ref struct {
    Host  string // empty => github.com
    Owner string
    Name  string
}
```

- `OriginURL(dir string) (string, error)` runs `git remote get-url origin` in `dir`.
- `ParseRemote(raw string) (Ref, error)` accepts:
  - `git@github.com:owner/repo.git`
  - `https://github.com/owner/repo.git`
  - `https://github.com/owner/repo`
  - `ssh://git@github.com/owner/repo.git`
  - `git@ghe.corp.com:team/repo.git` (host kept for Enterprise)
- `Resolve(override, dir string) (Ref, error)`: `-R owner/repo` wins, otherwise parse origin; error text must say which candidate failed.
- `Ref.Path(suffix string) string` → `repos/{owner}/{name}{suffix}`, so callers never string-concatenate paths.

### 2. gh access — `internal/ghapi`

One thin client, no per-feature abstraction:

```go
type Client struct {
    Bin    string    // "gh"
    DryRun bool
    Out    io.Writer
    Err    io.Writer
}

func (c Client) Run(ctx context.Context, args ...string) error
func (c Client) JSON(ctx context.Context, path string, dst any) error
func (c Client) Mutate(ctx context.Context, method, path string, body any) error
```

Rules baked into the client, not into commands:

- `JSON` decodes `gh api <path>` into `dst`; **404 is converted to `ErrNotFound`** so callers test `errors.Is(err, ghapi.ErrNotFound)` and treat "Pages off" as a state, not a failure.
- `Mutate` with `DryRun` prints `METHOD /path` + indented JSON body to `Out` and returns nil without executing.
- Rate limit: on `403` + `rate limit exceeded`, read `gh api rate_limit --jq '.rate.reset'`, sleep until reset (capped 120s), retry once. On `403 Resource not accessible by integration`, return `ErrScope` with the hint `gh auth refresh -s repo,workflow`; no retry.
- gh's stderr is always forwarded, never swallowed.

### 3. Output — `internal/ui`

- `Table(w io.Writer, rows [][2]string)` — two-column `text/tabwriter`, stable label order.
- `JSON(w io.Writer, v any)` — `json.Encoder` with two-space indent; same structs the table renders, so `-o json` and text never diverge.
- All values are JSON-native (`bool`, `string`, `[]string`), no custom marshalers.

### 4. Commands

**status** — resolves repo, then reads `repos/o/r`, `repos/o/r/pages`, `repos/o/r/actions/permissions`; renders visibility, default branch, pages (enabled/disabled + `html_url`), actions, topics. A 404 on pages/actions becomes `disabled`.

**visibility** — no arg prints current visibility. With arg:
- target == current → `already public`, exit 0.
- `public|private|internal` is validated locally (unknown value = exit 1, never reaches API).
- write path is `gh repo edit --visibility X --accept-visibility-change-consequences` (the accept flag is mandatory; plain PATCH silently misbehaves).
- `--dry-run` prints that exact command line.

**pages** — `status` prints `disabled` / `enabled` + URL + build type.
- `enable`: reads current state; already enabled → `already enabled: <url>`. Body: `{"source":{"branch":"main","path":"/"}}` for `legacy` (default), `{"build_type":"workflow"}` for `workflow`. POST `repos/o/r/pages`.
- `disable`: 404 → `already disabled`; otherwise DELETE `repos/o/r/pages`.

**topics** — `list` prints comma-joined names. `add` / `rm` accept comma-separated values or repeated flags, read current names, compute the delta set, and:
- delta empty → `already present` / `already absent`, exit 0.
- otherwise PUT `repos/o/r/topics` with the full new `{"names":[...]}` (PUT replaces the whole list).
- topics are lowercased and de-duplicated before the diff; GitHub rejects >20 topics — fail locally with a clear count.

**doctor** — `gh --version`, `gh auth status`, origin parse, `gh api rate_limit`. Prints one line per check with `ok` / `warn` / `fail`; exit 2 only when a check is `fail` (missing gh, unparsable origin).

### 5. Idempotency matrix

| Operation | Current-state read | Noop message | Write call |
|---|---|---|---|
| visibility | `repos/o/r` → `visibility` | `already public` | `gh repo edit ...` |
| pages enable | `GET pages` (404 = off) | `already enabled: <url>` | `POST pages` |
| pages disable | `GET pages` (404 = off) | `already disabled` | `DELETE pages` |
| topics add / rm | `GET topics` → `names` | `already present` / `already absent` | `PUT topics` |

### 6. Errors and exit codes

`0` success or already-desired · `1` usage/validation (`unknown visibility`, `>20 topics`, unparsable origin) · `2` gh or API failure (scope, rate limit persisted, non-404 HTTP error).

### 7. Template conformance

- Cobra commands registered in `cmd/root.go` `init()`; each has `Aliases`.
- Help strings live in `internal/config/assets/strings.yml` (`cmd.<name>.short`), read via viper — no hardcoded English in code.
- Flags use the `P` family (`StringP`, `BoolP`) with short names; no shorthand-less flags.
- Version stays `-ldflags -X cmd.version`, build via `just`. No Makefile, no npm build script.
- Tests: table-driven for `ParseRemote`, visibility validation, topics delta, and pages 404 handling. `gh` is faked via an injected runner func, so tests never touch the network.

## File Inventory

| Action | File |
|---|---|
| add | `internal/repo/repo.go`, `internal/repo/repo_test.go` |
| add | `internal/ghapi/ghapi.go`, `internal/ghapi/ghapi_test.go` |
| add | `internal/ui/ui.go` |
| add | `cmd/status.go`, `cmd/visibility.go`, `cmd/pages.go`, `cmd/topics.go`, `cmd/doctor.go` |
| modify | `cmd/root.go` (register subcommands, persistent flags, help from viper) |
| modify | `internal/config/assets/strings.yml` (command help text) |
| modify | `README.md`, add `llms.txt` |
| modify | `CLAUDE.md` (architecture section: internal/{repo,ghapi,ui}) |

## Success Criteria

1. `go build ./...` and `go test ./...` green; tests run offline.
2. On a real private repo: `ghx status` shows `visibility: private`, `pages: disabled`.
3. `ghx pages enable` succeeds and prints the URL; second run prints `already enabled: <url>`; with `-D` no request is sent.
4. `ghx visibility public -D` prints the full `gh repo edit --visibility public --accept-visibility-change-consequences` line without changing anything.
5. `ghx topics add cli,golang` then `ghx topics list` shows both; repeat add prints `already present`.
6. README and llms.txt examples are copy-paste runnable.

## Commit Strategy

One commit per task, messages strictly in English, conventional-commit prefixes, no push (user pushes manually):

1. `feat(repo): parse origin remote into owner and name`
2. `feat(ghapi): add gh api client with dry-run and 404 mapping`
3. `feat(ui): add table and json renderers`
4. `feat(cmd): add status overview command`
5. `feat(cmd): add visibility command`
6. `feat(cmd): add pages command`
7. `feat(cmd): add topics command`
8. `feat(cmd): add doctor command`
9. `docs: document ghx commands in readme and llms.txt`
