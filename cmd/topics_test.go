package cmd

import "testing"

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

func TestApplyTopicDelta(t *testing.T) {
	cur := []string{"cli", "golang"}
	cases := []struct {
		name    string
		add     bool
		in      []string
		want    []string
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
