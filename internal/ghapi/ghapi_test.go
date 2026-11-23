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
	var buf bytes.Buffer
	c := Client{Bin: "gh", DryRun: true, Out: &buf}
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
	if !strings.Contains(buf.String(), "POST /repos/o/r/pages") {
		t.Errorf("dry-run output missing request line: %q", buf.String())
	}
}

func TestMutateSendsBodyOnStdin(t *testing.T) {
	var seen []byte
	c := Client{Bin: "gh"}
	c.run = func(ctx context.Context, stdin []byte, args ...string) ([]byte, []byte, error) {
		seen = stdin
		return nil, nil, nil
	}
	if err := c.Mutate(context.Background(), "PUT", "repos/o/r/topics", map[string]any{"names": []string{"cli"}}); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	if !strings.Contains(string(seen), `"names":["cli"]`) {
		t.Errorf("body not passed on stdin: %s", seen)
	}
}

func TestExecDryRunPrintsCommand(t *testing.T) {
	called := false
	var buf bytes.Buffer
	c := Client{Bin: "gh", DryRun: true, Out: &buf}
	c.run = func(ctx context.Context, stdin []byte, args ...string) ([]byte, []byte, error) {
		called = true
		return nil, nil, nil
	}
	err := c.Exec(context.Background(), "repo", "edit", "o/r", "--visibility", "public", "--accept-visibility-change-consequences")
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if called {
		t.Error("dry-run must not call gh")
	}
	if !strings.Contains(buf.String(), "--accept-visibility-change-consequences") {
		t.Errorf("dry-run output missing accept flag: %q", buf.String())
	}
}
