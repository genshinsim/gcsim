package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strings"
	"text/tabwriter"
)

const (
	maxTeams = 20
	maxChars = 15
)

func mean(xs []float64) float64 {
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

func pct(old, now float64) float64 {
	if old == now {
		return 0
	}
	if old == 0 {
		return math.Inf(1)
	}
	return (now - old) / old * 100
}

func (d *diff) largestSeedChange() float64 {
	worst := 0.0
	for i := range d.now.dps {
		if p := pct(d.old.dps[i], d.now.dps[i]); math.Abs(p) > math.Abs(worst) {
			worst = p
		}
	}
	return worst
}

func (d *diff) charChanges() string {
	if len(d.old.chars) != len(d.now.chars) {
		return "team changed"
	}
	var out []string
	for i, c := range d.now.chars {
		was := d.old.chars[i]
		if was.name != c.name {
			return "team changed"
		}
		if changed(was.meanDPS, c.meanDPS) {
			out = append(out, fmt.Sprintf("%s %+.2f%%", c.name, pct(was.meanDPS, c.meanDPS)))
		}
	}
	return strings.Join(out, ", ")
}

type charSummary struct {
	name       string
	teams      int
	affected   int
	ownChanged int
}

func (c *comparison) byCharacter() []*charSummary {
	sums := make(map[string]*charSummary)
	for _, r := range c.results {
		if r.err != nil {
			continue
		}
		for _, ch := range r.entry.chars {
			if sums[ch.name] == nil {
				sums[ch.name] = &charSummary{name: ch.name}
			}
			sums[ch.name].teams++
		}
	}
	for _, d := range c.changed {
		for i, ch := range d.now.chars {
			s := sums[ch.name]
			s.affected++
			if i < len(d.old.chars) && changed(d.old.chars[i].meanDPS, ch.meanDPS) {
				s.ownChanged++
			}
		}
	}
	var out []*charSummary
	for _, s := range sums {
		if s.affected > 0 {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b *charSummary) int {
		return cmp.Or(
			cmp.Compare(b.affected, a.affected),
			cmp.Compare(a.teams, b.teams),
			cmp.Compare(a.name, b.name),
		)
	})
	return out
}

func limit(n, most int, all bool) int {
	if all || n <= most {
		return n
	}
	return most
}

func (c *comparison) report(w io.Writer, all bool) {
	same := len(c.results) - len(c.changed) - len(c.withoutGolden) - len(c.failed)
	fmt.Fprintf(w, "%d unchanged, %d changed, %d failed, %d without a golden, %d goldens without a config\n",
		same, len(c.changed), len(c.failed), len(c.withoutGolden), len(c.withoutConfig))

	if len(c.changed) > 0 {
		c.reportChanged(w, all)
	}
	if len(c.failed) > 0 {
		fmt.Fprintln(w, "\nFailed to run:")
		for _, id := range c.failed[:limit(len(c.failed), maxTeams, all)] {
			fmt.Fprintf(w, "  %s: %s\n", id, firstLine(c.results[id].err))
		}
		c.more(w, len(c.failed), maxTeams, all)
	}
	if len(c.withoutGolden) > 0 {
		fmt.Fprintln(w, "\nNo golden yet, run update to add:")
		for _, e := range c.withoutGolden[:limit(len(c.withoutGolden), maxTeams, all)] {
			fmt.Fprintf(w, "  %s\n", e.id)
		}
		c.more(w, len(c.withoutGolden), maxTeams, all)
	}
	if len(c.withoutConfig) > 0 {
		fmt.Fprintln(w, "\nConfig is gone, run update to remove the golden:")
		for _, id := range c.withoutConfig {
			fmt.Fprintf(w, "  %s\n", id)
		}
	}
}

func (c *comparison) reportChanged(w io.Writer, all bool) {
	fmt.Fprintln(w, "\nBy character:")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  character\tteams changed\town dps changed")
	chars := c.byCharacter()
	for _, s := range chars[:limit(len(chars), maxChars, all)] {
		fmt.Fprintf(tw, "  %s\t%d of %d\t%d\n", s.name, s.affected, s.teams, s.ownChanged)
	}
	tw.Flush()
	c.more(w, len(chars), maxChars, all)

	diffs := slices.Clone(c.changed)
	slices.SortStableFunc(diffs, func(a, b diff) int {
		return cmp.Compare(math.Abs(b.largestSeedChange()), math.Abs(a.largestSeedChange()))
	})
	fmt.Fprintln(w, "\nBy team, largest change first:")
	fmt.Fprintln(tw, "  config\tmean dps\tchange\tlargest seed\tcharacters")
	for _, d := range diffs[:limit(len(diffs), maxTeams, all)] {
		was, now := mean(d.old.dps), mean(d.now.dps)
		fmt.Fprintf(tw, "  %s\t%.0f -> %.0f\t%+.2f%%\t%+.2f%%\t%s\n",
			d.id, was, now, pct(was, now), d.largestSeedChange(), d.charChanges())
	}
	tw.Flush()
	c.more(w, len(diffs), maxTeams, all)
}

func (c *comparison) more(w io.Writer, n, most int, all bool) {
	if shown := limit(n, most, all); shown < n {
		fmt.Fprintf(w, "  ... and %d more, use -all to list them\n", n-shown)
	}
}

func reportCoverage(w io.Writer, goldens int, counts map[string]int) {
	fewestFirst := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[a], counts[b]), cmp.Compare(a, b))
	})
	missing := 0
	for _, n := range counts {
		if n == 0 {
			missing++
		}
	}
	fmt.Fprintf(w, "%d goldens cover %d of %d characters\n", goldens, len(counts)-missing, len(counts))

	if missing > 0 {
		fmt.Fprintln(w, "\nNo goldens:")
		for _, name := range fewestFirst[:missing] {
			fmt.Fprintf(w, "  %s\n", name)
		}
	}
	fmt.Fprintln(w, "\nGoldens per character, fewest first:")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, name := range fewestFirst[missing:] {
		fmt.Fprintf(tw, "  %s\t%d\n", name, counts[name])
	}
	tw.Flush()
}
