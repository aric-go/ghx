# GHX Repo Settings CLI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement ghx v1 — five repo-scoped Cobra commands (`status`, `visibility`, `pages`, `topics`, `doctor`) on top of the `gh` binary, idempotent and `--dry-run` previewable.

**Architecture:** `internal/repo` parses the origin remote into owner/name; `internal/ghapi` is the only place that shells out to `gh` (JSON decode, 404→`ErrNotFound`, dry-run printing, scope/rate-limit handling); `internal/ui` renders the same struct as table or JSON. `cmd/*.go` files only parse flags, call `ghapi`, and decide noop vs write.

**Tech Stack:** Go 1.27, Cobra 1.8, Viper 1.20, `text/tabwriter`, `encoding/json`, `os/exec`.

**Spec:** `docs/superpowers/specs/2026-11-23-ghx-repo-settings-cli-design.md`

**Commit rule:** one commit per task, messages strictly English, no `git push`.

---

### Task 1: Origin parsing — `internal/repo`

**Files:**
- Create: `internal/repo/repo.go`
- Test: `internal/repo/repo_test.go`

- [ ] **Step 1: Write the failing test**

`internal/repo/repo_test.go`:

```go
package repo

import "testing"

func TestParseRemote(t *testing.T) {
	cases := []struct {
		in    string
		host  string
		owner string
		name  string
	}{
		{"git@github.com:aric-go/ghx.git", "", "aric-go", "ghx"},
		{"https://github.com/aric-go/ghx.git", "", "aric-go", "ghx"},
		{"https://github.com/aric-go/ghx", "", "aric-go", "ghx"},
		{"ssh://git@github.com/aric-go/ghx.git", "", "aric-go", "ghx"},
		{"git@ghe.corp.com:team/ghx.git", "ghe.corp.com", "team", "ghx"},
	}
	for _, c := range cases {
		got, err := ParseRemote(c.in)
		if err != nil {
			t.Fatalf("ParseRemote(%q): %v", c.in, err)
		}
		if got.Host != c.host || got.Owner != c.owner || got.Name != c.name {
			t.Errorf("ParseRemote(%q) = %+v, want %s/%s@%s", c.in, got, c.owner, c.name, c.host)
		}
	}
}

func TestParseRemoteRejectsGarbage(t *testing.T) {
	for _, in := range []string{"", "not a url", "git@github.com:onlyowner"} {
		if _, err := ParseRemote(in); err == nil {
			t.Errorf("ParseRemote(%q) should fail", in)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/repo -v`
Expected: FAIL (undefined: ParseRemote)

- [ ] **Step 3: Write the implementation**

`internal/repo/repo.go`:

```go
package repo

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Ref is a repository on a GitHub host. Host is empty for github.com.
type Ref struct {
	Host  string
	Owner string
	Name  string
}

func (r Ref) String() string { return r.Owner + "/" + r.Name }

// Path builds an API path such as repos/o/r/pages.
func (r Ref) Path(suffix string) string {
	return "repos/" + r.Owner + "/" + r.Name + suffix
}

var ErrNoOrigin = errors.New("git remote origin not found")

// OriginURL returns the origin remote URL for the repo in dir.
func OriginURL(dir string) (string, error) {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", ErrNoOrigin
	}
	return strings.TrimSpace(string(out)), nil
}

// ParseRemote accepts scp-like, https and ssh:// remote URLs.
func ParseRemote(raw string) (Ref, error) {
	s := strings.TrimSuffix(strings.TrimSpace(raw), ".git")
	switch {
	case strings.HasPrefix(s, "git@"):
		// user@host:owner/repo
		at := strings.Index(s, "@")
		rest := s[at+1:]
		colon := strings.Index(rest, ":")
		if colon <= 0 {
			return Ref{}, fmt.Errorf("invalid scp-like remote: %q", raw)
		}
		return splitPath(rest[:colon], rest[colon+1:], raw)
	case strings.HasPrefix(s, "ssh://"):
		return parseURL(strings.TrimPrefix(s, "ssh://"), raw)
	case strings.HasPrefix(s, "http://"), strings.HasPrefix(s, "https://"):
		return parseURL(s[strings.Index(s, "://")+3:], raw)
	default:
		return Ref{}, fmt.Errorf("unsupported remote: %q", raw)
	}
}

func parseURL(hostPath, raw string) (Ref, error) {
	if at := strings.Index(hostPath, "@"); at >= 0 {
		hostPath = hostPath[at+1:]
	}
	slash := strings.Index(hostPath, "/")
	if slash <= 0 {
		return Ref{}, fmt.Errorf("invalid remote: %q", raw)
	}
	return splitPath(hostPath[:slash], hostPath[slash+1:], raw)
}

func splitPath(host, path, raw string) (Ref, error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return Ref{}, fmt.Errorf("invalid remote: %q", raw)
	}
	if host == "github.com" {
		host = ""
	}
	return Ref{Host: host, Owner: parts[0], Name: parts[1]}, nil
}

// Resolve prefers -R owner/repo, otherwise parses origin in dir.
func Resolve(override, dir string) (Ref, error) {
	if override != "" {
		parts := strings.Split(strings.TrimSuffix(override, ".git"), "/")
		if len(parts) != 2 {
			return Ref{}, fmt.Errorf("-R wants owner/repo, got %q", override)
		}
		return Ref{Host: "", Owner: parts[0], Name: parts[1]}, nil
	}
	url, err := OriginURL(dir)
	if err != nil {
		return Ref{}, err
	}
	return ParseRemote(url)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/repo -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/repo/
git commit -m "feat(repo): parse origin remote into owner and name"
```

---

### Task 2: gh client — `internal/ghapi`

**Files:**
- Create: `internal/ghapi/ghapi.go`
- Test: `internal/ghapi/ghapi_test.go`

- [ ] **Step 1: Write the failing test**

`internal/ghapi/ghapi_test.go`:

```go
package ghapi

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func fakeRun(stdout, stderr string, err error) Runner {
	return func(ctx context.Context, stdin []byte, args ...string) ([]byte, []byte, error) {
		return []byte(stdout), []byte(stderr), err
	}
}

func TestJSONDecodes(t *testing.T) {
	var dst struct {
		Visibility string `json:"visibility"`
	}
	c := Client{Bin: "gh", run: fakeRun(`{"visibility":"private"}`, "", nil)}
	if err := c.JSON(context.Background(), "repos/o/r", &dst); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	if dst.Visibility != "private" {
		t.Errorf("visibility = %q", dst.Visibility)
	}
}

func TestJSONMaps404(t *testing.T) {
	c := Client{Bin: "gh", run: fakeRun("", "gh: HTTP 404: Not Found", errors.New("exit 1"))}
	err := c.JSON(context.Background(), "repos/o/r/pages", &struct{}{})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("404 should map to ErrNotFound, got %v", err)
	}
}

func TestJSONMapsScope(t *testing.T) {
	c := Client{Bin: "gh", run: fakeRun("", "Resource not accessible by integration", errors.New("exit 1"))}
	err := c.JSON(context.Background(), "repos/o/r", &struct{}{})
	if !errors.Is(err, ErrScope) {
		t.Errorf("scope error should map to ErrScope, got %v", err)
	}
}

func TestMutateDryRunSendsNothing(t *testing.T) {
	called := false
	c := Client{Bin: "gh", DryRun: true, Out: &bytes.Buffer{}}
	c.run = func(ctx context.Context, stdin []byte, args ...string) ([]byte, []byte, error) {
		called = true
		return nil, nil, nil
	}
	if err := c.Mutate(context.Background(), "POST", "repos/o/r/pages", map[string]any{"build_type": "workflow"}); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	if called {
		t.Error("dry-run must not call gh")
	}
}

func TestMutateSendsBodyOnStdin(t *testing.T) {
	var seen []byte
	c := Client{Bin: "gh"}
	c.run = func(ctx context.Context, stdin []byte, args ...string) ([]byte, []byte, error) {
		seen = stdin
		return nil, nil, nil
	}
	_ = c.Mutate(context.Background(), "PUT", "repos/o/r/topics", map[string]any{"names": []string{"cli"}})
	if !strings.Contains(string(seen), `"names":["cli"]`) {
		t.Errorf("body not passed on stdin: %s", seen)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ghapi -v`
Expected: FAIL (undefined: Runner, Client, ErrNotFound, ErrScope)

- [ ] **Step 3: Write the implementation**

`internal/ghapi/ghapi.go`:

```go
package ghapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

var ErrNotFound = errors.New("http 404")
var ErrScope = errors.New("token missing repo scope")
var ErrRateLimit = errors.New("rate limited")

// Runner is the single seam used by tests.
type Runner func(ctx context.Context, stdin []byte, args ...string) (stdout, stderr []byte, err error)

// Client wraps the gh binary.
type Client struct {
	Bin    string
	DryRun bool
	Out    io.Writer
	run    Runner
}

func (c Client) runner() Runner {
	if c.run != nil {
		return c.run
	}
	return execRunner
}

func execRunner(ctx context.Context, stdin []byte, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Stdin = bytes.NewReader(stdin)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err := cmd.Run()
	return out.Bytes(), errBuf.Bytes(), err
}

// JSON runs gh api <path> and decodes the response into dst.
// Rate-limited calls wait for the window reset and retry exactly once.
func (c Client) JSON(ctx context.Context, path string, dst any) error {
	for attempt := 0; ; attempt++ {
		out, errBuf, err := c.runner()(ctx, nil, "api", path)
		if err == nil {
			if err := json.Unmarshal(out, dst); err != nil {
				return fmt.Errorf("decode %s: %w", path, err)
			}
			return nil
		}
		cerr := c.classify(err, errBuf)
		if !errors.Is(cerr, ErrRateLimit) || attempt == 1 {
			return cerr
		}
		if err := c.waitReset(ctx); err != nil {
			return cerr
		}
	}
}

// Mutate sends method+body to path, printing the request instead when DryRun.
func (c Client) Mutate(ctx context.Context, method, path string, body any) error {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	if c.DryRun {
		fmt.Fprintf(c.Out, "%s /%s\n%s\n", method, strings.TrimPrefix(path, "/"), indent(payload))
		return nil
	}
	args := []string{"api", "--input", "-", "-X", method, path}
	for attempt := 0; ; attempt++ {
		_, errBuf, err := c.runner()(ctx, payload, args...)
		if err == nil {
			return nil
		}
		cerr := c.classify(err, errBuf)
		if !errors.Is(cerr, ErrRateLimit) || attempt == 1 {
			return cerr
		}
		if err := c.waitReset(ctx); err != nil {
			return cerr
		}
	}
}

// Exec runs a non-api gh subcommand such as "repo edit" or "auth status".
func (c Client) Exec(ctx context.Context, args ...string) error {
	if c.DryRun {
		fmt.Fprintf(c.Out, "gh %s\n", strings.Join(args, " "))
		return nil
	}
	_, errBuf, err := c.runner()(ctx, nil, args...)
	if err != nil {
		return c.classify(err, errBuf)
	}
	return nil
}

func (c Client) classify(err error, stderr []byte) error {
	msg := string(stderr)
	switch {
	case strings.Contains(msg, "HTTP 404"):
		return ErrNotFound
	case strings.Contains(msg, "Resource not accessible"):
		return ErrScope
	case strings.Contains(msg, "rate limit"):
		return ErrRateLimit
	}
	return fmt.Errorf("gh: %s", strings.TrimSpace(msg))
}

// waitReset sleeps until the rate-limit window resets, capped at two minutes.
func (c Client) waitReset(ctx context.Context) error {
	var rl struct {
		Rate struct {
			Reset int64 `json:"reset"`
		} `json:"rate"`
	}
	out, _, err := c.runner()(ctx, nil, "api", "rate_limit")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(out, &rl); err != nil {
		return err
	}
	wait := time.Until(time.Unix(rl.Rate.Reset, 0))
	if wait <= 0 || wait > 2*time.Minute {
		wait = 2 * time.Minute
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
		return nil
	}
}

func indent(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, b, "  ", "  "); err != nil {
		return string(b)
	}
	return buf.String()
}
```

> `Exec` is added here because `visibility` needs `gh repo edit`, not `gh api`. Keep the dry-run print inside `Exec` so every write path has one preview mechanism.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ghapi -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ghapi/
git commit -m "feat(ghapi): add gh api client with dry-run and 404 mapping"
```

---

### Task 3: Renderers — `internal/ui`

**Files:**
- Create: `internal/ui/ui.go`

- [ ] **Step 1: Write the implementation**

`internal/ui/ui.go`:

```go
package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
)

// Table prints aligned label/value rows.
func Table(w io.Writer, rows [][2]string) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%s\n", r[0], r[1])
	}
	_ = tw.Flush()
}

// JSON prints v with two-space indent.
func JSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
```

- [ ] **Step 2: Verify it compiles**

Run: `go build ./internal/ui`
Expected: no output

- [ ] **Step 3: Commit**

```bash
git add internal/ui/
git commit -m "feat(ui): add table and json renderers"
```

---

### Task 4: Root wiring + `ghx status`

**Files:**
- Modify: `cmd/root.go`
- Create: `cmd/status.go`
- Modify: `internal/config/assets/strings.yml`

- [ ] **Step 1: Add persistent flags and shared helpers**

In `newRootCmd()` add flags; keep `version` injection and banner untouched:

```go
root.PersistentFlags().BoolP("dry-run", "D", false, "print the request without sending it")
root.PersistentFlags().StringP("output", "o", "text", "output format: text|json")
root.PersistentFlags().StringP("repo", "R", "", "target repo as owner/repo (default: origin)")
```

Add to `cmd/root.go`:

```go
func client(cmd *cobra.Command) ghapi.Client {
	dry, _ := cmd.Root().PersistentFlags().GetBool("dry-run")
	return ghapi.Client{Bin: "gh", DryRun: dry, Out: cmd.OutOrStdout()}
}

func targetRef(cmd *cobra.Command) (repo.Ref, error) {
	override, _ := cmd.Root().PersistentFlags().GetString("repo")
	return repo.Resolve(override, ".")
}

func asJSON(cmd *cobra.Command) bool {
	f, _ := cmd.Root().PersistentFlags().GetString("output")
	return f == "json"
}
```

- [ ] **Step 2: Write `cmd/status.go`**

```go
package cmd

import (
	"context"
	"errors"

	"ghx/internal/ghapi"
	"ghx/internal/repo"
	"ghx/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type statusView struct {
	Repo          string   `json:"repo"`
	Visibility    string   `json:"visibility"`
	DefaultBranch string   `json:"default_branch"`
	Pages         string   `json:"pages"`
	PagesURL      string   `json:"pages_url,omitempty"`
	Actions       string   `json:"actions"`
	Topics        []string `json:"topics"`
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "status",
		Aliases: []string{"st"},
		Short:   viper.GetString("cmd.status.short"),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			ref, err := targetRef(cmd)
			if err != nil {
				return err
			}
			c := client(cmd)
			var view statusView
			view.Repo = ref.String()

			var settings struct {
				Visibility    string `json:"visibility"`
				DefaultBranch string `json:"default_branch"`
			}
			if err := c.JSON(ctx, ref.Path(""), &settings); err != nil {
				return err
			}
			view.Visibility = settings.Visibility
			view.DefaultBranch = settings.DefaultBranch

			var pages struct {
				HTMLURL string `json:"html_url"`
				Status  string `json:"status"`
			}
			switch err := c.JSON(ctx, ref.Path("/pages"), &pages); {
			case errors.Is(err, ghapi.ErrNotFound):
				view.Pages = "disabled"
			case err != nil:
				return err
			default:
				view.Pages = "enabled"
				view.PagesURL = pages.HTMLURL
			}

			var actions struct {
				Enabled bool `json:"enabled"`
			}
			switch err := c.JSON(ctx, ref.Path("/actions/permissions"), &actions); {
			case errors.Is(err, ghapi.ErrNotFound):
				view.Actions = "disabled"
			case err != nil:
				return err
			default:
				view.Actions = map[bool]string{true: "enabled", false: "disabled"}[actions.Enabled]
			}

			var topics struct {
				Names []string `json:"names"`
			}
			if err := c.JSON(ctx, ref.Path("/topics"), &topics); err == nil {
				view.Topics = topics.Names
			}

			if asJSON(cmd) {
				return ui.JSON(cmd.OutOrStdout(), view)
			}
			ui.Table(cmd.OutOrStdout(), statusRows(view))
			return nil
		},
	}
}

func statusRows(v statusView) [][2]string {
	topics := "-"
	if len(v.Topics) > 0 {
		topics = joinComma(v.Topics)
	}
	pages := v.Pages
	if v.PagesURL != "" {
		pages += " (" + v.PagesURL + ")"
	}
	return [][2]string{
		{"repo", v.Repo},
		{"visibility", v.Visibility},
		{"default branch", v.DefaultBranch},
		{"pages", pages},
		{"actions", v.Actions},
		{"topics", topics},
	}
}
```

`joinComma` goes in `cmd/root.go` (one-liner using `strings.Join`). Register the command in `init()`: `rootCmd.AddCommand(newStatusCmd())`.

- [ ] **Step 3: Add the help strings**

Append to `internal/config/assets/strings.yml`:

```yaml
cmd:
  status:
    short: "Show visibility, Pages, Actions and topics of the current repo"
```

- [ ] **Step 4: Verify against a real repo**

Run: `just start status` (and `just start status -o json`)
Expected: table lists repo/visibility/branch/pages/actions/topics; pages shows `disabled` for a repo without Pages.

- [ ] **Step 5: Commit**

```bash
git add cmd/ internal/config/assets/strings.yml
git commit -m "feat(cmd): add status overview command"
```

---

### Task 5: `ghx visibility`

**Files:**
- Create: `cmd/visibility.go`
- Modify: `cmd/root.go` (register)
- Modify: `internal/config/assets/strings.yml`

- [ ] **Step 1: Write `cmd/visibility.go`**

```go
package cmd

import (
	"fmt"

	"ghx/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var validVisibility = map[string]bool{"public": true, "private": true, "internal": true}

func newVisibilityCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "visibility [public|private|internal]",
		Aliases: []string{"vis"},
		Short:   viper.GetString("cmd.visibility.short"),
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			ref, err := targetRef(cmd)
			if err != nil {
				return err
			}
			c := client(cmd)

			var settings struct {
				Visibility string `json:"visibility"`
			}
			if err := c.JSON(ctx, ref.Path(""), &settings); err != nil {
				return err
			}
			if len(args) == 0 {
				ui.Table(cmd.OutOrStdout(), [][2]string{{"repo", ref.String()}, {"visibility", settings.Visibility}})
				return nil
			}
			target := args[0]
			if !validVisibility[target] {
				return fmt.Errorf("unknown visibility %q (want public|private|internal)", target)
			}
			if settings.Visibility == target {
				fmt.Fprintf(cmd.OutOrStdout(), "already %s\n", target)
				return nil
			}
			argv := []string{"repo", "edit", ref.String(), "--visibility", target, "--accept-visibility-change-consequences"}
			if c.DryRun {
				fmt.Fprintf(cmd.OutOrStdout(), "gh %s\n", joinSpace(argv))
				return nil
			}
			return c.Exec(ctx, argv...)
		},
	}
}
```

Add `Exec` to `internal/ghapi` (respects `DryRun`, forwards stderr):

```go
func (c Client) Exec(ctx context.Context, args ...string) error {
	if c.DryRun {
		fmt.Fprintf(c.Out, "gh %s\n", strings.Join(args, " "))
		return nil
	}
	_, errBuf, err := c.runner()(ctx, nil, args...)
	if err != nil {
		return c.classify(ctx, err, errBuf)
	}
	return nil
}
```

`joinSpace` / `joinComma` helpers live in `cmd/root.go` wrapping `strings.Join`.

- [ ] **Step 2: Verify**

Run: `just start visibility -D public`
Expected: prints `gh repo edit aric-go/ghx --visibility public --accept-visibility-change-consequences` and changes nothing.
Run: `just start visibility`
Expected: `already public` when it is already public.

- [ ] **Step 3: Add help string + register, then commit**

```yaml
cmd:
  visibility:
    short: "Show or change the visibility of the current repo"
```

```bash
git add cmd/ internal/ghapi/ internal/config/assets/strings.yml
git commit -m "feat(cmd): add visibility command"
```

---

### Task 6: `ghx pages`

**Files:**
- Create: `cmd/pages.go`
- Modify: `cmd/root.go` (register)
- Modify: `internal/config/assets/strings.yml`

- [ ] **Step 1: Write `cmd/pages.go`**

```go
package cmd

import (
	"errors"
	"fmt"

	"ghx/internal/ghapi"
	"ghx/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type pagesState struct {
	Status    string `json:"status"`
	HTMLURL   string `json:"html_url"`
	BuildType string `json:"build_type"`
}

func newPagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "pages [enable|disable|status]",
		Aliases: []string{"pg"},
		Short:   viper.GetString("cmd.pages.short"),
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			action := "status"
			if len(args) == 1 {
				action = args[0]
			}
			ctx := cmd.Context()
			ref, err := targetRef(cmd)
			if err != nil {
				return err
			}
			c := client(cmd)
			branch, _ := cmd.Flags().GetString("branch")
			path, _ := cmd.Flags().GetString("path")
			buildType, _ := cmd.Flags().GetString("build-type")

			var cur pagesState
			err = c.JSON(ctx, ref.Path("/pages"), &cur)
			enabled := err == nil
			if err != nil && !errors.Is(err, ghapi.ErrNotFound) {
				return err
			}

			switch action {
			case "status":
				if !enabled {
					fmt.Fprintln(cmd.OutOrStdout(), "disabled")
					return nil
				}
				ui.Table(cmd.OutOrStdout(), [][2]string{
					{"repo", ref.String()}, {"pages", "enabled"},
					{"url", cur.HTMLURL}, {"build type", cur.BuildType},
				})
				return nil
			case "disable":
				if !enabled {
					fmt.Fprintln(cmd.OutOrStdout(), "already disabled")
					return nil
				}
				return c.Mutate(ctx, "DELETE", ref.Path("/pages"), nil)
			case "enable":
				if enabled {
					fmt.Fprintf(cmd.OutOrStdout(), "already enabled: %s\n", cur.HTMLURL)
					return nil
				}
				body := map[string]any{}
				if buildType == "workflow" {
					body["build_type"] = "workflow"
				} else {
					body["source"] = map[string]string{"branch": branch, "path": path}
				}
				if err := c.Mutate(ctx, "POST", ref.Path("/pages"), body); err != nil {
					return err
				}
				var created pagesState
				_ = c.JSON(ctx, ref.Path("/pages"), &created)
				fmt.Fprintf(cmd.OutOrStdout(), "enabled: %s\n", created.HTMLURL)
				return nil
			}
			return fmt.Errorf("unknown pages action %q (want enable|disable|status)", action)
		},
	}
	cmd.Flags().StringP("branch", "b", "main", "source branch for legacy build")
	cmd.Flags().StringP("path", "p", "/", "source path for legacy build")
	cmd.Flags().StringP("build-type", "t", "legacy", "build type: legacy|workflow")
	return cmd
}
```

- [ ] **Step 2: Verify**

Run: `just start pages status` → `disabled`
Run: `just start pages enable -D` → prints `POST /repos/o/r/pages` + body with `source.branch=main`
Run: `just start pages enable` twice → second prints `already enabled: <url>`

- [ ] **Step 3: Add help string + register, then commit**

```yaml
cmd:
  pages:
    short: "Show, enable or disable GitHub Pages for the current repo"
```

```bash
git add cmd/ internal/config/assets/strings.yml
git commit -m "feat(cmd): add pages command"
```

---

### Task 7: `ghx topics`

**Files:**
- Create: `cmd/topics.go`, `cmd/topics_test.go`
- Modify: `cmd/root.go` (register)
- Modify: `internal/config/assets/strings.yml`

- [ ] **Step 1: Write the failing test for the delta helper**

`cmd/topics_test.go`:

```go
package cmd

import "testing"

func TestApplyTopicDelta(t *testing.T) {
	cur := []string{"cli", "golang"}
	cases := []struct {
		name   string
		add    bool
		in     []string
		want   []string
		changed bool
	}{
		{"add new", true, []string{"Pages"}, []string{"cli", "golang", "pages"}, true},
		{"add existing", true, []string{"CLI"}, cur, false},
		{"rm existing", false, []string{"golang"}, []string{"cli"}, true},
		{"rm absent", false, []string{"docker"}, cur, false},
	}
	for _, c := range cases {
		got, changed := applyTopicDelta(cur, c.in, c.add)
		if changed != c.changed {
			t.Errorf("%s: changed = %v, want %v", c.name, changed, c.changed)
		}
		if !equalSlice(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
```

- [ ] **Step 2: Run it, expect failure**

Run: `go test ./cmd -run TestApplyTopicDelta -v`
Expected: FAIL (undefined: applyTopicDelta)

- [ ] **Step 3: Write `cmd/topics.go`**

```go
package cmd

import (
	"fmt"
	"sort"
	"strings"

	"ghx/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const maxTopics = 20

func newTopicsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "topics [list|add|rm]",
		Aliases: []string{"tp"},
		Short:   viper.GetString("cmd.topics.short"),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			ref, err := targetRef(cmd)
			if err != nil {
				return err
			}
			c := client(cmd)
			action := "list"
			if len(args) > 0 {
				action = args[0]
			}
			names, _ := cmd.Flags().GetStringSlice("names")
			if len(args) > 1 {
				names = append(names, strings.Split(args[1], ",")...)
			}

			var cur struct {
				Names []string `json:"names"`
			}
			if err := c.JSON(ctx, ref.Path("/topics"), &cur); err != nil {
				return err
			}

			switch action {
			case "list":
				if asJSON(cmd) {
					return ui.JSON(cmd.OutOrStdout(), cur.Names)
				}
				fmt.Fprintln(cmd.OutOrStdout(), strings.Join(cur.Names, ","))
				return nil
			case "add", "rm":
				if len(names) == 0 {
					return fmt.Errorf("%s needs topic names", action)
				}
				next, changed := applyTopicDelta(cur.Names, names, action == "add")
				if !changed {
					if action == "add" {
						fmt.Fprintln(cmd.OutOrStdout(), "already present")
					} else {
						fmt.Fprintln(cmd.OutOrStdout(), "already absent")
					}
					return nil
				}
				if len(next) > maxTopics {
					return fmt.Errorf("would exceed %d topics (%d)", maxTopics, len(next))
				}
				if err := c.Mutate(ctx, "PUT", ref.Path("/topics"), map[string]any{"names": next}); err != nil {
					return err
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", action, strings.Join(next, ","))
				return nil
			}
			return fmt.Errorf("unknown topics action %q (want list|add|rm)", action)
		},
	}
	cmd.Flags().StringSliceP("names", "n", nil, "topic names, repeatable or comma-separated")
	return cmd
}

func applyTopicDelta(cur, in []string, add bool) ([]string, bool) {
	set := map[string]bool{}
	for _, n := range cur {
		set[strings.ToLower(strings.TrimSpace(n))] = true
	}
	changed := false
	for _, n := range in {
		n = strings.ToLower(strings.TrimSpace(n))
		if n == "" {
			continue
		}
		if add && !set[n] {
			set[n] = true
			changed = true
		}
		if !add && set[n] {
			delete(set, n)
			changed = true
		}
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out, changed
}

func equalSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
```

- [ ] **Step 4: Run the test**

Run: `go test ./cmd -run TestApplyTopicDelta -v`
Expected: PASS

- [ ] **Step 5: Manual check, help string, commit**

Run: `just start topics` / `just start topics add -n cli,golang` / repeat add → `already present`

```yaml
cmd:
  topics:
    short: "List, add or remove topics of the current repo"
```

```bash
git add cmd/ internal/config/assets/strings.yml
git commit -m "feat(cmd): add topics command"
```

---

### Task 8: `ghx doctor`

**Files:**
- Create: `cmd/doctor.go`
- Modify: `cmd/root.go` (register)
- Modify: `internal/config/assets/strings.yml`

- [ ] **Step 1: Write `cmd/doctor.go`**

Checks, each printing `ok` / `warn` / `fail`:

```go
checks := []struct {
    label string
    run   func() (string, bool)
}{
    {"gh version", func() (string, bool) { /* exec gh --version */ }},
    {"auth", func() (string, bool) { /* exec gh auth status; capture stderr */ }},
    {"origin", func() (string, bool) { /* repo.Resolve("", ".") */ }},
    {"rate limit", func() (string, bool) { /* gh api rate_limit -> core.remaining */ }},
}
```

Implementation notes:
- `gh --version` and `gh auth status` go through `ghapi.Client.Exec` with a runner that captures output; simplest is a package-local `execCapture(args ...string) (string, error)` in `cmd/doctor.go` using `os/exec`.
- `gh auth status` writes to stderr on failure, so capture both and treat exit code as the signal.
- exit code 2 only if gh is missing or origin cannot be parsed; auth/rate-limit issues are `warn` and still exit 0.

- [ ] **Step 2: Verify**

Run: `just start doctor`
Expected: four lines, all `ok` on a healthy machine; try `PATH="" just start doctor` to see `fail` and exit 2.

- [ ] **Step 3: Add help string + register, then commit**

```yaml
cmd:
  doctor:
    short: "Check gh install, auth scopes, origin remote and rate limit"
```

```bash
git add cmd/ internal/config/assets/strings.yml
git commit -m "feat(cmd): add doctor command"
```

---

### Task 9: Docs

**Files:**
- Modify: `README.md`
- Create: `llms.txt`
- Modify: `CLAUDE.md` (architecture section)

- [ ] **Step 1: Rewrite `README.md`**

Must contain: one-line description, install (`just install` / `go install`), a command table with aliases, and three copy-paste examples:

```bash
ghx status
ghx visibility public -D
ghx pages enable
```

- [ ] **Step 2: Create `llms.txt`**

Plain-text, machine-readable summary for local AI tools: project one-liner, architecture (`cmd/` + `internal/{repo,ghapi,ui}`), command surface with flags, the two correctness rules (404 = pages off, visibility needs the accept flag), and build/test commands.

- [ ] **Step 3: Update `CLAUDE.md`**

Replace the template architecture section with the real one (`internal/repo`, `internal/ghapi`, `internal/ui`), note the idempotent + dry-run contract, and keep the existing conventions block untouched.

- [ ] **Step 4: Final validation**

Run: `go build ./... && go test ./... && just start status`
Expected: green, table renders.

- [ ] **Step 5: Commit**

```bash
git add README.md llms.txt CLAUDE.md
git commit -m "docs: document ghx commands in readme and llms.txt"
```
