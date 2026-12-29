package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func mustParse(t *testing.T, line string) *entry {
	t.Helper()
	e, err := parseEntry(line)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestSaveAndLoad(t *testing.T) {
	const line = "abc 1:100.50 116:99.00 | bennett=20.25 fischl=79.50"
	path := filepath.Join(t.TempDir(), "golden.txt")
	g := &goldens{entries: map[string]*entry{"abc": mustParse(t, line)}}
	if err := g.save(path); err != nil {
		t.Fatal(err)
	}
	got, err := loadGoldens(path)
	if err != nil {
		t.Fatal(err)
	}
	if s := got.entries["abc"].String(); s != line {
		t.Errorf("got %q, want %q", s, line)
	}
}

func TestParseEntryErrors(t *testing.T) {
	for _, line := range []string{"abc", "abc | bennett=1", "abc x:1 |", "abc 1 |", "abc 1:1 | bennett"} {
		if _, err := parseEntry(line); err == nil {
			t.Errorf("%q: expected an error", line)
		}
	}
}

func TestCompare(t *testing.T) {
	const base = "x 1:60000.00 2:50000.00 | bennett=5.00 fischl=54995.00"
	cases := []struct {
		name, now string
		changed   bool
	}{
		{"same", base, false},
		{"within tolerance", "x 1:60005.00 2:50000.00 | bennett=5.00 fischl=54995.00", false},
		{"one seed", "x 1:60007.00 2:50000.00 | bennett=5.00 fischl=54995.00", true},
		{"rounding of a small value", "x 1:60000.00 2:50000.00 | bennett=5.01 fischl=54995.00", false},
		{"only a character", "x 1:60000.00 2:50000.00 | bennett=5.50 fischl=54995.00", true},
		{"other team", "x 1:60000.00 2:50000.00 | bennett=5.00 amber=54995.00", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			old := &goldens{entries: map[string]*entry{"x": mustParse(t, base)}}
			res := map[string]result{"x": {entry: mustParse(t, tc.now)}}
			c := compare(old, map[string]string{"x": ""}, res)
			if got := len(c.changed) == 1; got != tc.changed {
				t.Errorf("changed = %v, want %v", got, tc.changed)
			}
		})
	}
}

func TestCompareAddedRemovedFailed(t *testing.T) {
	old := &goldens{entries: map[string]*entry{
		"broken": mustParse(t, "broken 1:1 |"),
		"gone":   mustParse(t, "gone 1:1 |"),
	}}
	res := map[string]result{
		"broken": {err: errors.New("boom\nstack trace")},
		"new":    {entry: mustParse(t, "new 1:1 |")},
	}
	c := compare(old, map[string]string{"broken": "", "new": ""}, res)
	if len(c.failed) != 1 || len(c.withoutGolden) != 1 || len(c.withoutConfig) != 1 || len(c.changed) != 0 {
		t.Fatalf("failed %v, added %v, removed %v, changed %v", c.failed, c.withoutGolden, c.withoutConfig, c.changed)
	}
	var sb strings.Builder
	c.report(&sb, false)
	if out := sb.String(); !strings.Contains(out, "broken: boom\n") || strings.Contains(out, "stack trace") {
		t.Errorf("unexpected report:\n%s", out)
	}
}

func TestCountByCharacter(t *testing.T) {
	g := &goldens{entries: map[string]*entry{
		"x": mustParse(t, "x 1:3 | bennett=1 fischl=2"),
		"y": mustParse(t, "y 1:1 | bennett=1"),
	}}
	counts := g.countByCharacter()
	for name, want := range map[string]int{"bennett": 2, "fischl": 1, "amber": 0} {
		if got, ok := counts[name]; !ok || got != want {
			t.Errorf("%s = %d (listed: %v), want %d", name, got, ok, want)
		}
	}
}
