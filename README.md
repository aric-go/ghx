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
| `ghx pages [enable\|disable\|status]` | `pg` | Toggle GitHub Pages, optionally with branch/path or workflow build |
| `ghx home [show\|<url>\|pages\|clear]` | `hp` | Show or set the repo Website; `pages` copies the Pages URL in |
| `ghx topics [list\|add\|rm]` | `tp` | List, add or remove topics |
| `ghx doctor` | `doc` | Check gh install, auth, origin remote and rate limit |

Global flags: `-D, --dry-run` · `-o, --output text|json` · `-R, --repo owner/repo`.

## Examples

```bash
ghx status
ghx status -o json

ghx visibility private
ghx visibility public -D          # prints the gh repo edit command, changes nothing

ghx pages status
ghx pages enable                  # legacy build from main:/ by default
ghx pages enable -t workflow      # build with a GitHub Actions workflow instead
ghx pages disable

ghx home                          # what the Website field holds now
ghx home pages                    # Website = this repo's Pages URL
ghx home https://example.com      # any URL
ghx home clear                    # unset
ghx home pages -D                 # prints the gh repo edit line

ghx topics                        # cli,golang
ghx topics add -n cli,golang
ghx topics rm -n cli
```

## Behaviour you can rely on

- **Idempotent**: already in the desired state prints `already ...` and exits 0, without sending a request.
- **Previewable**: `-D` prints `METHOD /path` plus body, or the exact `gh repo edit` line, and never touches the network.
- **404 means off**: `GET .../pages` returns 404 when Pages is disabled; ghx reports `disabled` rather than failing.
- **`home pages` needs a live Pages**: when Pages is disabled it tells you to run `ghx pages enable` instead of writing a guessed URL.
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
