# Development setup

How to set up a machine to build, test and run gcsim. For the pull request workflow and the character/weapon/artifact checklists, see [CONTRIBUTING.md](../CONTRIBUTING.md).

Supported platforms are Linux, macOS and Windows through WSL2. Native Windows mostly works for core Go work, but isn't covered here.

## What you need

Install only what the area you're working on needs.

| Area | What it is | Tools |
| --- | --- | --- |
| Core | the simulator (`pkg/`, `internal/`, `cmd/gcsim`) and the pipeline that generates character, weapon and artifact data (`pipeline/`) | Git, Go 1.27, [Task](https://taskfile.dev), golangci-lint v2.13.1 |
| UI | web app, docs site and config editor (`ui/`) | everything in Core, plus Node 24 and pnpm 11.5.1 |
| Protos | `.proto` files in `protos/` | [buf](https://buf.build/docs/cli/installation/) |
| Backend | `backend/`, `containers/` | Docker with Compose |

- **UI needs Core's tools.** `pnpm start` builds the simulator to WebAssembly with Go and Task.
- **Protos needs network access to buf.build.** Code generation uses buf's remote plugins, so you don't need protoc or any protoc-gen-* plugins. The generated code is committed, so you only need buf if you change a `.proto` file.
- **The other code generators need no install.** enumer and msgp run with `go tool` from the `tool` block in `go.mod`. Everything else runs with `go run`.

Versions in use:

| Tool | Version | Pinned in |
| --- | --- | --- |
| Go | 1.27.0 | `go.mod`, `multiverse.lock`, CI |
| golangci-lint | v2.13.1 | `multiverse.lock`, `.github/workflows/golangci-lint.yml` |
| Node | 24.x (CI: 24.14.0) | `.github/actions/yarn-setup-and-test/action.yml` |
| pnpm | 11.5.1 | `packageManager` in `ui/package.json` |

There are two ways to install them: Nix (option A) or by hand (option B).

## Option A: Nix and direnv (recommended)

The repo has a Nix flake (`flake.nix`) that provides Go, golangci-lint, Task, buf, Node, pnpm, gopls and gofumpt. The Go and golangci-lint versions match CI. direnv loads the environment automatically when you `cd` into the repo.

The flake does not provide Docker or the Playwright browsers. Install those separately if you need them.

### 1. Install Nix

Use the [Determinate Systems installer](https://docs.determinate.systems/determinate-nix/). It turns flakes on by default and comes with an uninstaller (`/nix/nix-installer uninstall`).

```sh
curl -fsSL https://install.determinate.systems/nix | sh -s -- install
```

On macOS you can use the graphical `.pkg` installer from the same page.

If you prefer the [official installer](https://nixos.org/download/), you have to turn flakes on yourself:

```sh
# Linux, and WSL2 with systemd (multi-user)
curl --proto '=https' --tlsv1.2 -L https://nixos.org/nix/install | sh -s -- --daemon
# macOS
curl --proto '=https' --tlsv1.2 -L https://nixos.org/nix/install | sh

# turn on flakes
mkdir -p ~/.config/nix
echo 'experimental-features = nix-command flakes' >> ~/.config/nix/nix.conf
```

### 2. Install direnv and nix-direnv

1. Install [direnv](https://direnv.net/docs/installation.html) with your package manager:
   - `sudo apt install direnv`
   - `brew install direnv`
   - `sudo dnf install direnv`
   - `sudo pacman -S direnv`
2. Hook direnv into your shell by adding one line to the end of your rc file:

   ```sh
   eval "$(direnv hook zsh)"   # ~/.zshrc
   eval "$(direnv hook bash)"  # ~/.bashrc
   ```

3. Install [nix-direnv](https://github.com/nix-community/nix-direnv#installation). It caches the environment so that entering the directory stays fast.

### 3. Allow the repo

```sh
cd gcsim
direnv allow
```

The first load downloads the toolchain and takes a few minutes. Check that it worked with `go version`, which should print `go1.27.0`.

Without direnv, run `nix develop` from the repo root to get the same environment.

### Things to know about the Nix environment

- **No automatic Go downloads.** The environment sets `GOTOOLCHAIN=local`. If `go.mod` is bumped before `multiverse.lock`, Go commands fail with `go.mod requires go >= X (running go 1.27.0; GOTOOLCHAIN=local)`. Pull the latest `main` and run `direnv reload`.
- **No cgo, so no race detector.** The environment sets `CGO_ENABLED=0`, which turns off `go test -race`. If you need it, run `CGO_ENABLED=1 go test -race ./...` (this requires a C compiler).

## Option B: Install the tools yourself

Install the versions from the table above. The install commands below are from each tool's official docs.

### Go

Any Go from 1.21 onwards works. Go reads `go.mod` and downloads 1.27.0 automatically (this is `GOTOOLCHAIN=auto`, the default). See [Go toolchains](https://go.dev/doc/toolchain).

- **Linux and WSL2:** follow [go.dev/doc/install](https://go.dev/doc/install):
  1. Download the tarball.
  2. Run `sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.27.*.linux-amd64.tar.gz`.
  3. Add `/usr/local/go/bin` and `$(go env GOPATH)/bin` to your `PATH`.
- **macOS:** use the `.pkg` from [go.dev/dl](https://go.dev/dl/), or `brew install go`.

### Task

| Platform | Command |
| --- | --- |
| macOS | `brew install go-task/tap/go-task` |
| Ubuntu, Debian, WSL2 | `curl -1sLf 'https://dl.cloudsmith.io/public/task/task/setup.deb.sh' \| sudo -E bash && sudo apt install task` |
| any | `sh -c "$(curl --location https://taskfile.dev/install.sh)" -- -d -b ~/.local/bin` |

Other methods are on the [Task installation page](https://taskfile.dev/docs/installation).

### golangci-lint

Use the official install script and pin the version CI uses. The golangci-lint docs [discourage `go install`](https://golangci-lint.run/docs/welcome/install/local/).

```sh
curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b "$(go env GOPATH)/bin" v2.13.1
```

The repo's VS Code settings run golangci-lint through the Go extension's `golangci-lint-v2` lint tool, which expects a binary named `golangci-lint-v2`. You have two options:

- Let the Go extension install it when it prompts. It installs the extension's default version, which may differ from CI.
- Link the pinned binary under that name:

  ```sh
  ln -s "$(go env GOPATH)/bin/golangci-lint" "$(go env GOPATH)/bin/golangci-lint-v2"
  ```

### Node and pnpm (UI only)

1. Install Node 24 with a version manager such as [fnm](https://github.com/Schniz/fnm) or [mise](https://mise.jdx.dev):
   - fnm: `fnm install 24`
   - mise: `mise use node@24`
2. Enable Corepack, which ships with Node 24. Corepack reads `packageManager` from `ui/package.json` and runs pnpm 11.5.1:

   ```sh
   corepack enable
   ```

   On Node 25 and later, Corepack is no longer bundled. There, install pnpm with `npm install -g pnpm@11.5.1` instead.

### buf (protos only)

| Platform | Command |
| --- | --- |
| macOS, or Linux with Homebrew | `brew install bufbuild/buf/buf` |
| Linux, WSL2 | download the binary from the [buf releases](https://github.com/bufbuild/buf/releases) |

Full instructions are on the [buf installation page](https://buf.build/docs/cli/installation/).

### Docker (backend only)

- **Linux:** install [Docker Engine](https://docs.docker.com/engine/install/) with the Compose plugin.
- **macOS:** install [Docker Desktop](https://docs.docker.com/desktop/setup/install/mac-install/). It needs a paid license for larger companies. [OrbStack](https://orbstack.dev) and [colima](https://github.com/abiosoft/colima) are alternatives.
- **WSL2:** see below.

## Windows (WSL2)

1. In an administrator PowerShell, run `wsl --install` and reboot. This installs Ubuntu with WSL 2 and systemd turned on. See [Microsoft's guide](https://learn.microsoft.com/en-us/windows/wsl/install).
2. **Keep the repo inside the Linux filesystem** (for example `~/code/gcsim`), not under `/mnt/c`. File access across the Windows/Linux boundary is much slower, and file watching (used by `pnpm start` and `task dev-server-mode`) doesn't work there.
3. Follow option A or option B inside Ubuntu, using the Linux commands.
4. Open the repo with VS Code's WSL extension: run `code .` from inside WSL.
5. For Docker, install **either** [Docker Desktop with the WSL 2 backend](https://docs.docker.com/desktop/features/wsl/) **or** Docker Engine inside Ubuntu. Don't install both.

## Getting the code

gcsim uses a fork workflow. Fork `genshinsim/gcsim` on GitHub, then:

```sh
git clone git@github.com:<you>/gcsim.git
cd gcsim
git remote add upstream git@github.com:genshinsim/gcsim.git
```

Start each change from the latest upstream:

```sh
git fetch upstream
git switch --create my-feature upstream/main
```

Push branches to your fork (`origin`) and open pull requests against `genshinsim/gcsim`.

## Common tasks

Run all of these from the repo root unless noted otherwise. Run `task --list` to see the documented Task targets.

### Run a simulation

```sh
go run ./cmd/gcsim -c config.txt -sample sample.json -gz
```

This writes a gzipped sample to `sample.json`. Upload it on the [sample page](https://gcsim.app/sample/upload) to view it.

`task dev-server-mode` runs the local server (`cmd/server`) and restarts it whenever a Go file changes.

### Run the pipeline

The pipeline generates character, weapon and artifact data (`*.dm.*` files, curves, the docs reference pages and the editor name tables) from the game's datamine. Run it after adding or changing a character, weapon or artifact `config.yml`.

On a fresh clone the datamine cache is empty, so the first run has to download it:

```sh
task pipeline -- run -remote
```

The download is about 600 MB and is cached in `pipeline/_cache/`. Later runs can use plain `task pipeline`.

To read from a local checkout of the datamine instead, set `DM_REPO=/path/to/data`.

To print a starting `config.yml` for a new character, run:

```sh
task pipeline -- init --name <name> --id <id> --depot <depot>
```

### Generate code

| After changing | Run |
| --- | --- |
| `.proto` files | `task protos` |
| keywords, stats, elements or actions in `pkg/gcs/ast` | `task editor-keys` |
| `ui/packages/editor/src/language/gcsim.grammar` | `pnpm --filter @gcsim/editor build:grammar` (from `ui/`) |
| attribute enums in `pkg/core/attributes` | `task enumer` |

`task build` runs the protos, pipeline and editor-keys steps together. It needs buf.

### Lint and test Go

```sh
task lint       # golangci-lint, as CI runs it
task lint-fix   # apply automatic fixes
```

CI runs only part of the Go test suite, because some older tests under `./pkg/...` are known to fail:

```sh
go test ./backend/... ./internal/... ./pkg/gcs/... ./pkg/reactable/...
```

Also run the tests for whatever package you changed, for example `go test ./internal/characters/<name>/...`.

### UI

```sh
cd ui
pnpm install
pnpm start        # builds the wasm, watches it, and runs the web app at the Vite dev URL
pnpm start:docs   # docs site
pnpm storybook    # component library
```

The web dev server forwards `/api` to `https://gcsim.app`, so loading shared results needs network access.

Before opening a PR, run the same checks as CI:

```sh
pnpm -r typecheck
pnpm lint            # pnpm format applies fixes
pnpm --filter '!@gcsim/e2e' -r test
```

The end-to-end tests use Playwright and need browsers installed. See [`ui/packages/e2e/README.md`](../ui/packages/e2e/README.md).

### Backend

`backend/docker/docker-compose.yml` runs MongoDB, mongo-express and the jadechamber API with local-only credentials:

```sh
backend/docker/manual-build.sh   # builds the jadechamber binary
cd backend/docker && docker compose up
```

The backend tests use stored fixtures and don't need a running database: `go test ./backend/...`.

## Editor setup

VS Code is the supported editor. Open the repo root and install the recommended extensions when prompted. The list is in `.vscode/extensions.json`.

- **Go (`golang.go`):** lints with golangci-lint on save and formats with `golangci-lint-v2 fmt` (gofumpt and goimports). See [golangci-lint](#golangci-lint) for the binary name.
- **Biome (`biomejs.biome`):** formats and lints the UI code.
- **direnv (`mkhl.direnv`):** loads the Nix environment into VS Code, so the Go extension uses the Nix toolchain. Only needed with option A.

## Further reading

- [`CONTRIBUTING.md`](../CONTRIBUTING.md): PR guidelines and checklists
- [`ui/packages/e2e/README.md`](../ui/packages/e2e/README.md): end-to-end tests
- [`scripts/wasmbench/README.md`](../scripts/wasmbench/README.md): benchmarking the wasm build
