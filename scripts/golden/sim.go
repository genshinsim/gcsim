package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/gcs/parser"
	"github.com/genshinsim/gcsim/pkg/simulation"
	_ "github.com/genshinsim/gcsim/pkg/simulator" // registers characters, weapons and artifacts
	"github.com/genshinsim/gcsim/pkg/stats"
)

// result is the outcome of running one config with all of its seeds.
type result struct {
	entry *entry
	err   error
}

// runAll runs every config with the seeds from its golden, or defaultSeeds if it has none.
func runAll(configs map[string]string, old map[string]*entry, opt options) map[string]result {
	type job struct {
		id    string
		seeds []int64
	}
	jobs := make(chan job)
	results := make(map[string]result, len(configs))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range opt.workers {
		wg.Go(func() {
			for j := range jobs {
				e, err := runConfig(j.id, configs[j.id], j.seeds, opt.timeout)
				mu.Lock()
				results[j.id] = result{entry: e, err: err}
				mu.Unlock()
			}
		})
	}
	for id := range configs {
		seeds := defaultSeeds
		if e, ok := old[id]; ok {
			seeds = e.seeds
		}
		jobs <- job{id: id, seeds: seeds}
	}
	close(jobs)
	wg.Wait()
	return results
}

// runConfig runs one config with each seed. Per character DPS is averaged over the seeds.
func runConfig(id, cfg string, seeds []int64, timeout time.Duration) (*entry, error) {
	e := &entry{id: id, seeds: seeds}
	for _, seed := range seeds {
		res, err := runWithTimeout(cfg, seed, timeout)
		if err != nil {
			return nil, fmt.Errorf("seed %d: %w", seed, err)
		}
		if e.chars == nil {
			for i := range res.Characters {
				e.chars = append(e.chars, charDPS{name: res.Characters[i].Name})
			}
		}
		e.dps = append(e.dps, res.DPS)
		for i := range res.Characters {
			total := 0.0
			for j := range res.Characters[i].DamageEvents {
				total += res.Characters[i].DamageEvents[j].Damage
			}
			e.chars[i].dps += total * 60 / float64(res.Duration) / float64(len(seeds))
		}
	}
	return e, nil
}

// runWithTimeout keeps a config that loops forever from hanging the whole check. The stuck
// goroutine can't be stopped, so it is left behind until the program exits.
func runWithTimeout(cfg string, seed int64, timeout time.Duration) (stats.Result, error) {
	type outcome struct {
		res stats.Result
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		res, err := runSeed(cfg, seed)
		done <- outcome{res, err}
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case o := <-done:
		return o.res, o.err
	case <-timer.C:
		return stats.Result{}, fmt.Errorf("still running after %v", timeout)
	}
}

// runSeed runs one iteration the same way pkg/worker does. It doesn't use pkg/simulator
// because that only returns statistics aggregated over all iterations.
//
//nolint:nonamedreturns // needed to turn a panic during setup into an error
func runSeed(cfg string, seed int64) (res stats.Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	file := ast.NewFile()
	simcfg, actions, err := parser.New(file, cfg).Parse()
	if err != nil {
		return res, err
	}
	if len(simcfg.Errors) > 0 {
		return res, errors.Join(simcfg.Errors...)
	}
	simcfg.Settings.CollectStats = []string{"damage"}

	c, err := simulation.NewCore(seed, false, simcfg)
	if err != nil {
		return res, err
	}
	ev, err := eval.NewEvaluator(file, actions, c)
	if err != nil {
		return res, err
	}
	s, err := simulation.New(simcfg, ev, c)
	if err != nil {
		return res, err
	}
	res, err = s.Run()
	return res, err
}

// firstLine shortens errors that carry a stack trace.
func firstLine(err error) string {
	line, _, _ := strings.Cut(strings.TrimSpace(err.Error()), "\n")
	return line
}
