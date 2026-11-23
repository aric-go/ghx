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

var (
	ErrNotFound  = errors.New("not found (404)")
	ErrScope     = errors.New("token missing repo scope")
	ErrRateLimit = errors.New("rate limited")
)

// Error is a gh or API failure; cmd maps it to exit code 2.
type Error struct{ Msg string }

func (e *Error) Error() string { return "gh: " + e.Msg }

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
		bin := c.Bin
		if bin == "" {
			bin = "gh"
		}
		fmt.Fprintf(c.Out, "%s %s\n", bin, strings.Join(args, " "))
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
	return &Error{Msg: strings.TrimSpace(msg)}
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
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return string(b)
	}
	pretty, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return string(b)
	}
	return string(pretty)
}
