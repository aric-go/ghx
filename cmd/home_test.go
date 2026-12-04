package cmd

import "testing"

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
