// golden is a local smoke test for unintended changes to sim results. It runs every config
// in configs/ with fixed seeds and compares the DPS to the numbers committed in golden.txt.
// See README.md for the workflow.
//
// Usage, from the repo root:
//
//	task golden:check [-- -all]
//	task golden:update
//	task golden:coverage
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

type options struct {
	dir     string
	workers int
	timeout time.Duration
	all     bool
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "golden:", err)
		os.Exit(1)
	}
}

func run(args []string, w io.Writer) error {
	usage := errors.New("usage: task golden:check|golden:update|golden:coverage [-- flags]")
	if len(args) == 0 {
		return usage
	}
	var opt options
	fs := flag.NewFlagSet("golden "+args[0], flag.ContinueOnError)
	fs.StringVar(&opt.dir, "dir", filepath.Join("scripts", "golden"), "directory holding configs/ and golden.txt")
	fs.IntVar(&opt.workers, "workers", runtime.GOMAXPROCS(0), "number of sims to run at once")
	fs.DurationVar(&opt.timeout, "timeout", time.Minute, "give up on a single run after this long")
	fs.BoolVar(&opt.all, "all", false, "list every difference instead of only the largest")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if opt.workers < 1 {
		return errors.New("-workers must be at least 1")
	}

	if fusesFloats(1+0x1p-30, 1-0x1p-30, -1) {
		return errors.New("built with fused multiply-add, which rounds differently on each CPU type. Use the task, or run:\n" +
			"  go run -gcflags=all=-d=fmahash=qn ./scripts/golden " + strings.Join(args, " "))
	}

	switch args[0] {
	case "check":
		_, err := check(w, opt)
		return err
	case "update":
		return update(w, opt)
	case "coverage":
		return coverage(w, opt)
	default:
		return usage
	}
}

// check reruns every config with its golden seeds and reports what changed.
func check(w io.Writer, opt options) (*comparison, error) {
	configs, err := loadConfigs(filepath.Join(opt.dir, "configs"))
	if err != nil {
		return nil, err
	}
	old, err := loadGoldens(filepath.Join(opt.dir, "golden.txt"))
	if err != nil {
		return nil, err
	}

	start := time.Now()
	results := runAll(configs, old.entries, opt)
	c := compare(old, configs, results)
	fmt.Fprintf(w, "ran %d configs in %.1fs\n", len(configs), time.Since(start).Seconds())
	c.report(w, opt.all)
	return c, nil
}

// update does a check, then rewrites the goldens that changed. Entries that are within
// tolerance keep their old numbers, so the diff only shows real changes. A config that fails
// to run keeps its old golden.
func update(w io.Writer, opt options) error {
	c, err := check(w, opt)
	if err != nil {
		return err
	}
	next := &goldens{entries: maps.Clone(c.old.entries)}
	for _, d := range c.changed {
		next.entries[d.id] = d.now
	}
	for _, e := range c.added {
		next.entries[e.id] = e
	}
	for _, id := range c.removed {
		delete(next.entries, id)
	}

	fmt.Fprintln(w)
	if len(c.changed)+len(c.added)+len(c.removed) == 0 {
		fmt.Fprintln(w, "golden.txt is already up to date")
		return nil
	}
	path := filepath.Join(opt.dir, "golden.txt")
	if err := next.save(path); err != nil {
		return err
	}
	fmt.Fprintf(w, "wrote %s: %d changed, %d added, %d removed\n", path, len(c.changed), len(c.added), len(c.removed))
	return nil
}

func coverage(w io.Writer, opt options) error {
	path := filepath.Join(opt.dir, "golden.txt")
	g, err := loadGoldens(path)
	if err != nil {
		return err
	}
	if len(g.entries) == 0 {
		return fmt.Errorf("no goldens found in %s (run from the repo root, or set -dir)", path)
	}
	reportCoverage(w, len(g.entries), g.countByCharacter())
	return nil
}

// fusesFloats reports whether the compiler turned x*y + z into a single instruction that rounds
// once instead of twice. It does on arm64 by default but not on amd64, and the tiny difference
// can flip a borderline check in the sim. The arguments must be picked so that x*y isn't exact.
//
//go:noinline
func fusesFloats(x, y, z float64) bool {
	return x*y+z != float64(x*y)+z // the conversion forces x*y to be rounded
}

// loadConfigs returns the text of every configs/<id>.txt by id.
func loadConfigs(dir string) (map[string]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.txt"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no configs found in %s (run from the repo root, or set -dir)", dir)
	}
	configs := make(map[string]string, len(paths))
	for _, p := range paths {
		id := strings.TrimSuffix(filepath.Base(p), ".txt")
		if strings.ContainsAny(id, " \t|#") {
			return nil, fmt.Errorf("config name %q must not contain spaces, | or #", id)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		configs[id] = string(b)
	}
	return configs, nil
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}
