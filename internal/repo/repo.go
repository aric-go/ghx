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
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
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
