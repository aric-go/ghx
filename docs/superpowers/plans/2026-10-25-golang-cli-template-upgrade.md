# Golang CLI Template Upgrade Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Upgrade the golang-cli template: embed config (fix CWD bug), ldflags version injection, vstamp integration (replacing syncv), lint config, example tests, local pre-commit validation.

**Architecture:** Keep Cobra + Viper + npm-scripts + husky + release-it. Config moves to `internal/config/assets/strings.yml` embedded via `go:embed`. Version is a package var in `cmd/root.go` injected via `-ldflags -X cmd.version=$(vst show)`; vstamp keeps it in sync from `package.json` (release-it's bump target).

**Tech Stack:** Go 1.21, Cobra, Viper, go:embed, vstamp (vst), golangci-lint, husky, release-it.

**Spec:** `docs/superpowers/specs/2026-10-25-golang-cli-template-upgrade-design.md`

---

### Task 1: Move config to internal/config/assets + embed

**Files:**
- Create: `internal/config/assets/strings.yml` (moved from `internal/assets/strings.yml`)
- Delete: `internal/assets/strings.yml`
- Modify: `internal/config/config.go`
- Test: `internal/config/config_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/config/config_test.go`:

```go
package config

import (
	"testing"

	"github.com/spf13/viper"
)

func TestInitConfig(t *testing.T) {
	viper.Reset()
	if err := InitConfig(); err != nil {
		t.Fatalf("InitConfig() error = %v", err)
	}
	if got := viper.GetString("app.welcome"); got == "" {
		t.Error("app.welcome should be non-empty after InitConfig")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/config -v`
Expected: FAIL (compile error: `InitConfig` returns nothing / assets file not present in package dir)

- [ ] **Step 3: Move the config file and write the implementation**

```bash
mkdir -p internal/config/assets
git mv internal/assets/strings.yml internal/config/assets/strings.yml
```

Replace `internal/config/config.go` entirely:

```go
package config

import (
	"embed"

	"github.com/spf13/viper"
)

//go:embed assets/strings.yml
var assetsFS embed.FS

// InitConfig reads the embedded strings.yml into viper.
func InitConfig() error {
	viper.SetConfigType("yaml")
	return viper.ReadConfig(assetsFS)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/config -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/config/
git commit -m "refactor: embed config into binary via go:embed"
```

---

### Task 2: Version injection + rootCmd cleanup

**Files:**
- Modify: `cmd/root.go`
- Modify: `internal/config/config.go` callers (init() must handle error)
- Test: `cmd/root_test.go`

- [ ] **Step 1: Write the failing tests**

Create `cmd/root_test.go`:

```go
package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestRootVersionOutput(t *testing.T) {
	if err := config.InitConfig(); err != nil {
		t.Fatalf("InitConfig: %v", err)
	}
	var buf bytes.Buffer
	root := newRootCmd()
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"--version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(buf.String(), "dev") {
		t.Errorf("version output should contain default 'dev', got: %q", buf.String())
	}
}

func TestRootWelcomeOutput(t *testing.T) {
	_ = config.InitConfig()
	var buf bytes.Buffer
	root := newRootCmd()
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	welcome := viper.GetString("app.welcome")
	if !strings.Contains(buf.String(), welcome) {
		t.Errorf("root output should contain welcome %q, got: %q", welcome, buf.String())
	}
}
```

Note: import `golang-cli/internal/config` at the top of the test file.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./cmd -v`
Expected: FAIL (compile error: `newRootCmd` undefined)

- [ ] **Step 3: Rewrite cmd/root.go**

Replace `cmd/root.go` entirely:

```go
package cmd

import (
	"fmt"
	"os"

	"golang-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// version is injected at build time via -ldflags "-X cmd.version=<ver>".
var version = "dev"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "gocli",
		Short:   viper.GetString("app.description"),
		Version: version,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "🌈 %s!\n\n", viper.GetString("app.welcome"))
			_ = cmd.Help()
		},
	}
	root.SetVersionTemplate("{{with .Name}}{{printf \"%s \" .}}{{end}}{{printf \"version %s\" .Version}}\n")
	return root
}

var rootCmd = newRootCmd()

// Execute runs the root command. It is called by main.main().
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	if err := config.InitConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading config:", err)
		os.Exit(1)
	}
	rootCmd.Short = viper.GetString("app.description")
}
```

Key changes: `var version = "dev"` for ldflags injection; Cobra built-in `Version` (the hand-written `--version/-v` flag is deleted); `Short` reads the real description from config; `InitConfig` error is handled in `init()`, not inside the config package.

Note: tests call `newRootCmd()` after `config.InitConfig()` in the test itself, so they get populated viper values. Package-level `rootCmd` still works for production `Execute()`.

- [ ] **Step 4: Run all tests**

Run: `go test ./...`
Expected: PASS (both packages)

- [ ] **Step 5: Commit**

```bash
git add cmd/root.go cmd/root_test.go internal/config/config.go
git commit -m "feat: inject version via ldflags, read strings from config, testable rootCmd factory"
```

---

### Task 3: vstamp.yaml + build scripts + go.mod tidy

**Files:**
- Create: `vstamp.yaml`
- Modify: `package.json` (build scripts)
- Modify: `go.mod` / `go.sum` (via `go mod tidy`)

- [ ] **Step 1: Create vstamp.yaml**

```yaml
source: package.json

targets:
  - file: cmd/root.go
    pattern: '(var version = ")[^"]*(")'
```

Do NOT add a README target yet (Task 5 adds it together with the README version line).

- [ ] **Step 2: Verify vst sync works**

Run: `vst sync && grep 'var version' cmd/root.go && vst check`
Expected: `1 target(s): 0 updated, 0 unchanged` (version stays `dev` because package.json version `1.0.0`… wait — sync will write `1.0.0` over `dev`).

Correction: package.json version is `1.0.0`. After this step, `cmd/root.go` will read `var version = "1.0.0"`. That is correct and expected — commit the synced value:

```bash
git add vstamp.yaml cmd/root.go
git commit -m "chore: add vstamp config, sync version from package.json"
```

- [ ] **Step 3: Update package.json build scripts**

Replace the build scripts section:

```json
  "scripts": {
    "tidy": "go mod tidy",
    "start": "go run main.go",
    "build": "go build -ldflags \"-s -w -X cmd.version=$(vst show)\" -o dist/gocli main.go",
    "build:macos": "go build -ldflags \"-s -w -X cmd.version=$(vst show)\" -o dist/gocli main.go",
    "build:linux": "GOOS=linux GOARCH=amd64 go build -ldflags \"-s -w -X cmd.version=$(vst show)\" -o dist/gocli-linux-amd64 main.go",
    "build:windows": "GOOS=windows GOARCH=amd64 go build -ldflags \"-s -w -X cmd.version=$(vst show)\" -o dist/gocli-windows-amd64.exe main.go",
    "bin:link": "ln -sf $(pwd)/dist/gocli /usr/local/bin/gocli",
    "bin:unlink": "rm /usr/local/bin/gocli",
    "prepare": "husky",
    "release": "release-it"
  },
```

- [ ] **Step 4: Verify build injects the version**

Run: `npm run build && ./dist/gocli --version`
Expected: `gocli version 1.0.0`

Also verify CWD-independence:

```bash
cd /tmp && /Users/afei/github/aric-tpls/golang-cli/dist/gocli
```

Expected: welcome message prints (no config error).

- [ ] **Step 5: Tidy go.mod**

Run: `npm run tidy && grep viper go.mod`
Expected: `github.com/spf13/viper v1.20.1` appears in a `require (...)` block WITHOUT the `// indirect` comment.

- [ ] **Step 6: Commit**

```bash
git add package.json go.mod go.sum
git commit -m "build: inject version via vst show ldflags; tidy go.mod (viper direct)"
```

---

### Task 4: .release-it.json hook + .golangci.yml + pre-commit

**Files:**
- Modify: `.release-it.json`
- Create: `.golangci.yml`
- Create: `.husky/pre-commit`

- [ ] **Step 1: Update .release-it.json hooks**

Change the `hooks` block to:

```json
  "hooks": {
    "after:init": ["t2k"],
    "after:bump": ["vst sync", "npm run build"]
  },
```

(`syncv -p cmd/root.go` is removed.)

- [ ] **Step 2: Create .golangci.yml**

```yaml
linters:
  enable:
    - govet
    - errcheck
    - staticcheck
    - unused
    - misspell
```

- [ ] **Step 3: Create .husky/pre-commit**

```bash
go build ./... && go test ./...
```

Make it executable: `chmod +x .husky/pre-commit`.

Note: if golangci-lint is installed locally (`which golangci-lint`), optionally run `golangci-lint run` once and fix any findings in the files touched by this plan only.

- [ ] **Step 4: Commit**

```bash
git add .release-it.json .golangci.yml .husky/pre-commit
git commit -m "chore: release hooks use vst sync; add golangci-lint config and pre-commit checks"
```

---

### Task 5: README version line + docs update

**Files:**
- Modify: `README.md`
- Modify: `CLAUDE.md`
- Modify: `vstamp.yaml`

- [ ] **Step 1: Add version line to README.md**

Insert near the top (after the title):

```markdown
> Version: 1.0.0
```

- [ ] **Step 2: Add README target to vstamp.yaml**

Append to `targets`:

```yaml
  - file: README.md
    pattern: '(> Version: )\d+\.\d+\.\d+'
```

Verify: `vst sync && vst check` — expected: README unchanged, check clean.

- [ ] **Step 3: Update CLAUDE.md**

Update these sections to reflect:
- Config: `internal/config/assets/strings.yml` embedded via `go:embed`, read by `config.InitConfig()` (returns error)
- Version: `cmd/root.go` `var version = "dev"`, injected via `-ldflags -X cmd.version=$(vst show)`; `vstamp.yaml` syncs from `package.json`; release flow = release-it bump → `vst sync` → build
- Testing: `newRootCmd()` factory pattern for tests

- [ ] **Step 4: Commit**

```bash
git add README.md CLAUDE.md vstamp.yaml
git commit -m "docs: reflect embed config, version injection and vstamp flow"
```

---

### Task 6: Final verification

- [ ] **Step 1: Run the full validation suite**

```bash
go build ./... && go test ./... && vst check && npm run build && ./dist/gocli --version
```

Expected: build OK, tests PASS, `0 drift(s)`, `gocli version 1.0.0`.

- [ ] **Step 2: CWD-independence smoke test**

```bash
cd /tmp && /Users/afei/github/aric-tpls/golang-cli/dist/gocli && /Users/afei/github/aric-tpls/golang-cli/dist/gocli --version
```

Expected: welcome output + version output, no config errors.

- [ ] **Step 3: Confirm go.mod state**

Run: `grep viper go.mod` — confirm no `// indirect` on viper line.
