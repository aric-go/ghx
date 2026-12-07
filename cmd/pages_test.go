package cmd

import (
	"reflect"
	"testing"
)

func TestSameHomepage(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want bool
	}{
		{"identical", "https://a.github.io/r/", "https://a.github.io/r/", true},
		{"trailing slash differs", "https://a.github.io/r/", "https://a.github.io/r", true},
		{"both unset", "", "", true},
		{"unset vs set", "", "https://a.github.io/r/", false},
		{"different host", "https://a.github.io/r/", "https://b.github.io/r/", false},
		{"different path", "https://a.github.io/r/", "https://a.github.io/r2/", false},
	}
	for _, c := range cases {
		if got := sameHomepage(c.a, c.b); got != c.want {
			t.Errorf("%s: sameHomepage(%q, %q) = %v, want %v", c.name, c.a, c.b, got, c.want)
		}
	}
}

func TestNormalizePagesPath(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", "/"},
		{"/", "/"},
		{"docs", "/docs"},
		{"/docs", "/docs"},
		{"/docs/", "/docs"},
		{"  /docs/  ", "/docs"},
	}
	for _, c := range cases {
		if got := normalizePagesPath(c.in); got != c.want {
			t.Errorf("normalizePagesPath(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPagesSourceMatches(t *testing.T) {
	cases := []struct {
		name            string
		cur             pagesState
		buildType, b, p string
		want            bool
	}{
		{"same main docs", pagesState{BuildType: "legacy", Source: pagesSource{"main", "/docs"}}, "legacy", "main", "docs", true},
		{"different branch", pagesState{BuildType: "legacy", Source: pagesSource{"main", "/docs"}}, "legacy", "gh-pages", "/docs", false},
		{"different path", pagesState{BuildType: "legacy", Source: pagesSource{"main", "/"}}, "legacy", "main", "/docs", false},
		{"empty build type means legacy", pagesState{Source: pagesSource{"gh-pages", "/"}}, "legacy", "gh-pages", "/", true},
		{"workflow matches", pagesState{BuildType: "workflow"}, "workflow", "main", "/", true},
		{"legacy to workflow", pagesState{BuildType: "legacy", Source: pagesSource{"main", "/"}}, "workflow", "main", "/", false},
	}
	for _, c := range cases {
		if got := pagesSourceMatches(c.cur, c.buildType, c.b, c.p); got != c.want {
			t.Errorf("%s: pagesSourceMatches() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPagesBody(t *testing.T) {
	cases := []struct {
		name                    string
		buildType, branch, path string
		want                    map[string]any
	}{
		{"legacy docs", "legacy", "main", "docs", map[string]any{"source": map[string]string{"branch": "main", "path": "/docs"}}},
		{"legacy root", "legacy", "gh-pages", "/", map[string]any{"source": map[string]string{"branch": "gh-pages", "path": "/"}}},
		{"workflow", "workflow", "main", "/", map[string]any{"build_type": "workflow"}},
	}
	for _, c := range cases {
		got, err := pagesBody(c.buildType, c.branch, c.path)
		if err != nil {
			t.Errorf("%s: pagesBody() error = %v", c.name, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: pagesBody() = %v, want %v", c.name, got, c.want)
		}
	}
	if _, err := pagesBody("jekyll", "main", "/"); err == nil {
		t.Error("pagesBody() should reject an unknown build type")
	}
}
