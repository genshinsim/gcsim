# golden

A local smoke test for unintended changes to sim results. It runs every config in `configs/` with
fixed seeds and compares the DPS to the numbers committed in `golden.txt`. It isn't part of CI.

## Workflow

Run it from the repo root. A check takes a few seconds.

1. Make your change, then see what it moved:

   ```sh
   go run ./scripts/golden check
   ```

2. Decide if that's what you expected. A fix to one character should only change teams with that
   character. The report starts with a count per character to make this easy to see.
3. If it is, update the goldens and commit them with your change:

   ```sh
   go run ./scripts/golden update
   ```

`check` always exits with 0 if it could run, even if results changed. Add `-all` to list every
difference instead of only the largest.

If main already differs from the goldens before your change, someone merged without updating them.
Run `update` on main first so that your diff only shows your own change.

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

New characters, weapons and sets aren't covered until someone adds a config that uses them.

## A team changed for no reason

- **Different CPU type:** arm64 and amd64 round some float math differently. Rarely, that flips a
  borderline check in the sim, such as HP being above 70%, and that seed plays out differently. The
  committed seeds were picked to match on both, but a code change can put a team on an edge again.
  Give the team other seeds, or delete it if it keeps happening.
- **Random rolls in a different order:** a harmless refactor can change which roll goes to which hit.
  Teams with that character then move by a few percent in both directions.
