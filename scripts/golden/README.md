# golden

A local smoke test for unintended changes to sim results. It runs every config in `configs/` with
fixed seeds and compares the DPS to the numbers committed in `golden.txt`. It isn't part of CI.

## Workflow

Run it from the repo root. A check takes a few seconds.

1. Make your change, then see what it moved:

   ```sh
   task golden:check
   ```

2. Decide if that's what you expected. A fix to one character should only change teams with that
   character. The report starts with a count per character to make this easy to see.
3. If it is, update the goldens and commit them with your change:

   ```sh
   task golden:update
   ```

`check` always exits with 0 if it could run, even if results changed. To list every
difference instead of only the largest, run `task golden:check -- -all`.

If main already differs from the goldens before your change, someone merged without updating them.
Run `update` on main first so that your diff only shows your own change.

## Coverage

To see how many goldens each character has, and which characters have none, run:

```sh
task golden:coverage
```

It only reads `golden.txt` and doesn't run any sims.

## Reading golden.txt

One line per config:

```
69F6RFTNTTKJ 1:40209.51 2:40718.17 3:40128.03 | barbara=8750.23 fischl=17937.67 ...
```

Seed 1 gave the team 40209.51 DPS, and so on. After the `|` is each character's DPS, averaged over
those seeds. Changes of 0.01% or less are ignored, and `update` leaves those lines alone.

To see which ability caused a change, run that config with `cmd/gcsim` on the old and new code.

## Configs

Each file in `configs/` is a normal config. The file name without `.txt` is its id. Most came from
the old gcsim database and are named by their entry id. The `kqm-` ones are newer entries from KQM's
database (db.kqm.gg). They were picked to cover the character/weapon, character/set and
character/constellation combinations found there.

- **Add:** put a `.txt` file in `configs/` and run `update`. It uses seeds 1, 2 and 3.
- **Remove:** delete the file and run `update`.
- **Change seeds:** edit the numbers before the colons in `golden.txt` and run `update`.

New characters, weapons and sets aren't covered until someone adds a config that uses them. Run
`task golden:coverage` to list the characters that still need one.

## Random rolls in a different order

A harmless refactor can change which random roll goes to which hit. Teams with that character then
move by a few percent in both directions.

## Why it needs special build flags

On arm64, Go combines a multiply and an add into one instruction (FMA) that rounds once instead of
twice. On amd64 it doesn't by default. The difference is tiny, but it can flip a borderline check in
the sim, such as HP being above 70%, and then that seed plays out differently.

The tasks build with `-gcflags=all=-d=fmahash=qn`, which turns this off so that goldens match on both.
It's a compiler debug flag, so a future Go version could change it. The tool refuses to run if it
detects FMA. Normal builds of gcsim aren't affected.
