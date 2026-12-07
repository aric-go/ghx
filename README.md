# ghx

> Go CLI: one-line, idempotent repo settings on top of gh.

`gh` is a stateless RPC client: one repo, one call, no idea what the current state is, and re-running the same command is a gamble. Many repo settings also hide behind raw `gh api` calls.

ghx turns those into verbs you can run twice safely, preview with `--dry-run`, and read back with `status`.

## Install

```bash
just install     # build + symlink into /usr/local/bin
# or
go install .
```

## Commands

| Command | Alias | What it does |
|---|---|---|
| `ghx status` | `st` | Visibility, Pages, Actions, default branch and topics of the current repo |
| `ghx visibility [public\|private\|internal]` | `vis` | Show or change repo visibility |
| `ghx pages [enable\|disable\|status\|home\|<url>\|clear]` | `pg` | Manage Pages and the repo Website (`home` uses the Pages URL) |
| `ghx topics [list\|add\|rm]` | `tp` | List, add or remove topics |
| `ghx doctor` | `doc` | Check gh install, auth, origin remote and rate limit |

Global flags: `-D, --dry-run` · `-o, --output text|json` · `-R, --repo owner/repo`.

## Common operations

Every recipe below is safe to re-run. Add `-D` to print the request without sending it, or `-R owner/repo` to target another repo.

### Serve `docs/` from `main`

```bash
ghx pages enable -b main -p /docs
ghx pages status                 # source should read main:/docs
```

The folder needs to exist on `main` and contain the site entry file (usually `index.html`).

### Serve the `gh-pages` branch root

```bash
# create the branch first if it does not exist
git switch --orphan gh-pages
# add the site files, then:
git add . && git commit -m "pages" && git push -u origin gh-pages

ghx pages enable -b gh-pages -p /
```

### Build from a GitHub Actions workflow

```bash
ghx pages enable -t workflow
```

The repo needs a Pages workflow, for example `.github/workflows/pages.yml`.

### Point the Website field at the live Pages URL

```bash
ghx pages home
ghx pages clear                  # unset it again
```

### Turn Pages off

```bash
ghx pages disable
```

## Examples

```bash
ghx status
ghx status -o json

ghx visibility private
ghx visibility public -D          # prints the gh repo edit command, changes nothing

ghx pages                         # Pages status + Website
ghx pages status                  # same, alias of the default action
ghx pages enable                  # legacy build from main:/ by default
ghx pages disable

ghx pages home                    # Website = this repo's Pages URL
ghx pages https://example.com     # Website = any URL
ghx pages clear                   # unset Website
ghx pages https://example.com -D  # prints the gh repo edit line

ghx topics                        # cli,golang
ghx topics add -n cli,golang
ghx topics rm -n cli
```

## Behaviour you can rely on

- **Idempotent**: already in the desired state prints `already ...` and exits 0, without sending a request.
- **Previewable**: `-D` prints `METHOD /path` plus body, or the exact `gh repo edit` line, and never touches the network.
- **404 means off**: `GET .../pages` returns 404 when Pages is disabled; ghx reports `disabled` rather than failing.
- **Source flags converge**: with Pages already on, explicit `-b` / `-p` / `-t` sends `PATCH .../pages` to switch the source; matching source prints `already enabled`. Plain `pages enable` leaves an existing source alone.
- **`pages home` needs a live Pages**: when Pages is disabled it tells you to run `ghx pages enable` instead of writing a guessed URL.
- **Visibility needs the accept flag**: writes go through `gh repo edit --visibility X --accept-visibility-change-consequences`.
- **Exit codes**: `0` success or already desired · `1` usage error · `2` gh or API failure.

## Docs

Full documentation: <https://aric-go.github.io/ghx/>

## Develop

```bash
just start status       # run without building
go test ./...           # tests are offline; gh is faked
just build-unix-like    # dist/ghx + dist/ghx-linux-amd64
```
