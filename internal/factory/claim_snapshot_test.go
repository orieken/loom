package factory

import (
	"strings"
	"testing"
)

func TestKeepsSnapshot(t *testing.T) {
	base := "---\nid: a\nbudget:\n  max-usd: 25\n  max-hours: 3\nscope:\n  paths: [x]\n---\n\n# Title\nbudget: in the body\n"
	cases := []struct {
		name    string
		updated string
		want    bool
	}{
		{"identical", base, true},
		{"budget raised", strings.Replace(base, "max-usd: 25", "max-usd: 55", 1), true},
		{"budget line added", strings.Replace(base, "  max-hours: 3\n", "  max-hours: 3\n  max-attempts: 2\n", 1), true},
		{"scope changed", strings.Replace(base, "paths: [x]", "paths: [y]", 1), false},
		{"body changed", base + "more\n", false},
		{"budget text in body changed", strings.Replace(base, "budget: in the body", "budget: elsewhere", 1), false},
		{"key after budget changed", strings.Replace(base, "scope:", "scopes:", 1), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := keepsSnapshot([]byte(base), []byte(tc.updated)); got != tc.want {
				t.Errorf("keepsSnapshot = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWithoutBudgetLeavesContentWithoutFrontmatter(t *testing.T) {
	for _, content := range []string{"", "budget:\n  max-usd: 1\n", "---\nbudget:\n  max-usd: 1\n"} {
		if got := string(withoutBudget([]byte(content))); got != content {
			t.Errorf("withoutBudget(%q) = %q, want it unchanged", content, got)
		}
	}
}
