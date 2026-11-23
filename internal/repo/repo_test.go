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

func TestRefPath(t *testing.T) {
	r := Ref{Owner: "aric-go", Name: "ghx"}
	if got := r.Path("/pages"); got != "repos/aric-go/ghx/pages" {
		t.Errorf("Path = %q", got)
	}
	if got := r.String(); got != "aric-go/ghx" {
		t.Errorf("String = %q", got)
	}
}
