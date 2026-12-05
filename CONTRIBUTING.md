# Contributing Guidelines

## Licensing of contributions

gcsim is licensed under the [GNU Affero General Public License v3.0](LICENSE) (AGPLv3) effective 2026-09-19. Released versions up to and including v2.47.2 were under the [MIT License](LICENSE-MIT).

By submitting a contribution (e.g. a pull request), you agree that your contribution is licensed under the AGPLv3, the license of this project.

If you would like to contribute code to this project, please follow these pull request guidelines:

0. (Optional but encouraged) Find at least one maintainer interested in your PR.
1. Fork the project.
2. Create a branch specifically for the feature you are contributing.
3. (Optional but encouraged) Rebase your branch as needed. Please see quick reference if you are new to git.
4. After you are happy with your work, please make sure to submit a Pull Request from the feature branch. You are heavily discouraged from making pull requests from your main branch, because we may not be able to get to your PR before you make new changes to your PR.

Character PR checklist:

- [ ] New character package
- [ ] Generate config in character package with pipeline
- [ ] Run pipeline with added config (generates character curve, talent stats, `.dm.json` files, and the config editor's highlighting and completion of the name and its shortcuts)
- [ ] Shortcuts for character
- [ ] Normal Attack
- [ ] Charge Attack / Aimed Shot
- [ ] Skill
- [ ] Burst
- [ ] A1
- [ ] A4
- [ ] C1
- [ ] C2
- [ ] C3
- [ ] C4
- [ ] C5
- [ ] C6
- [ ] Other necessary talents (custom dash/jump, low/high plunge, ...)
- [ ] Hitlag
- [ ] ICD
- [ ] StrikeType
- [ ] PoiseDMG (blunt attacks only for now)
- [ ] Hitboxes
- [ ] Attack durability
- [ ] Particles
- [ ] Frames
- [ ] Update documentation
- [ ] Xingqiu/Yelan N0 (optional)
- [ ] Xianyun Plunge (optional)

Weapon PR checklist:

- [ ] New weapon package
- [ ] Generate config in weapon package with pipeline
- [ ] Run pipeline with added config (generates weapon curve, `.dm.json` files, and the config editor's highlighting and completion of the name and its shortcuts)
- [ ] Shortcuts for weapon
- [ ] Weapon passive (might include an attack)
- [ ] Update documentation

Artifact PR checklist:

- [ ] New artifact package
- [ ] Generate config in artifacts package with pipeline
- [ ] Run pipeline with added config (generates `.dm.json` files, and the config editor's highlighting and completion of the name and its shortcuts)
- [ ] Shortcuts for artifact
- [ ] 2pc
- [ ] 4pc
- [ ] Update documentation

Please try to be explicit about what is complete or incomplete.

Items may be omitted when irrelevant.

<details><summary>Click to expand copy-paste friendly version</summary>

```
Character PR checklist:

- [ ] New character package
- [ ] Generate config in character package with pipeline
- [ ] Run pipeline with added config (generates character curve, talent stats, `.dm.json` files, and the config editor's highlighting and completion of the name and its shortcuts)
- [ ] Normal Attack
- [ ] Charge Attack / Aimed Shot
- [ ] Skill
- [ ] Burst
- [ ] A1
- [ ] A4
- [ ] C1
- [ ] C2
- [ ] C3
- [ ] C4
- [ ] C5
- [ ] C6
- [ ] Other necessary talents (custom dash/jump, low/high plunge, ...)
- [ ] Hitlag
- [ ] ICD
- [ ] StrikeType
- [ ] PoiseDMG (blunt attacks only for now)
- [ ] Hitboxes
- [ ] Attack durability
- [ ] Particles
- [ ] Frames
- [ ] Update documentation
- [ ] Xingqiu/Yelan N0 (optional)
- [ ] Xianyun Plunge (optional)

Weapon PR checklist:

- [ ] New weapon package
- [ ] Generate config in weapon package with pipeline
- [ ] Run pipeline with added config (generates weapon curve, `.dm.json` files, and the config editor's highlighting and completion of the name and its shortcuts)
- [ ] Weapon passive (might include an attack)
- [ ] Update documentation

Artifact PR checklist:

- [ ] New artifact package
- [ ] Generate config in artifacts package with pipeline
- [ ] Run pipeline with added config (generates `.dm.json` files, and the config editor's highlighting and completion of the name and its shortcuts)
- [ ] 2pc
- [ ] 4pc
- [ ] Update documentation

```

</details>

# Git/Github Quick Reference Guide

For those who are new to git/github

`git checkout -b newbranchname` creates a new branch from your current branch
If you have committed code, but upon finishing your feature, the main branch has progressed, you are encouraged to rebase it to ensure it still works.
Please reach out for help if you are not sure how to do this step, the following steps can be dangerous and you can lose your work if not done correctly.

To rebase your branch you will need to run the command

```

git rebase --onto <newparent> <oldparent>
git push -f

```

Where new parent is the commitment hash of the newest commit on the main branch and old parent is the commitment hash of the oldest common commitment between your feature branch and the main branch.

# Development Setup

See [docs/development.md](docs/development.md) for installing the toolchain (Nix or manual, on Linux, macOS and WSL2), building, running the pipeline, and testing.

# Config Editor

The config editor (`ui/packages/editor`) highlights and completes names from generated files, so they never need editing by hand:

- Character, weapon and artifact names and their shortcuts (`src/language/names/*.dm.json`) come from `task pipeline`.
- Keywords, stats, elements and actions (`src/language/keys.gen.json`) come from `pkg/gcs/ast`. After changing them, run `task editor-keys`; a Go test fails if the committed file is out of date.
- The parser (`src/language/parser.gen.ts`) is built from `src/language/gcsim.grammar`. After changing the grammar, run `pnpm --filter @gcsim/editor build:grammar` from `ui/`; a test fails if the committed parser is out of date.
