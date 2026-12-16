# Toolchain Programs

The `toolchain/` module builds the external CLI programs and provides the
build, test and lint entry points. The program list is defined once in
[`toolchain/programs.json`](../toolchain/programs.json).

Each command is a `main` package under its own folder:
`toolchain/build/`, `toolchain/build-webapp/`, `toolchain/clean/`,
`toolchain/install/`, `toolchain/lint/`, `toolchain/package/` and
`toolchain/test/`.
Flag parsing for a command lives in its `main.go`. Command implementations live
under `toolchain/internal/utils/<name>/`:

| Command | Implementation |
|:--|:--|
| `toolchain/build` | `toolchain/internal/utils/build` |
| `toolchain/build-webapp` | `toolchain/internal/utils/webapp` |
| `toolchain/clean` | `toolchain/internal/utils/clean` |
| `toolchain/install` | `toolchain/internal/utils/install` |
| `toolchain/lint` | `toolchain/internal/utils/lint` |
| `toolchain/package` | `toolchain/internal/utils/packaging` |
| `toolchain/test` | `toolchain/internal/utils/test` |

## Manifest

Every entry describes one installed binary:

```json
{
	"name": "dnsx",
	"folder": "dnsx",
	"repository": "https://github.com/projectdiscovery/dnsx.git",
	"version": "v1.3.1",
	"source": "./cmd/dnsx"
}
```

| Field | Meaning |
|:------|:--------|
| `name` | Installed binary name and `allowed-programs` entry. |
| `folder` | Folder name below `vendor/`. Entries may share a folder. |
| `repository` | Git repository URL. |
| `version` | Pinned tag. |
| `source` | Go package path passed to `go build`, relative to the repository. |

## Make Targets

Run these from the repository root. The definitions live in the
[`Makefile`](../Makefile).

| Target | Action |
|:-------|:-------|
| `make` | Build the web app, clone and build programs, build all exocomp binaries and the installer. |
| `make quick` | Build the web app and host-platform binaries only. Skips programs and the installer. |
| `make linux` | Build for Linux. |
| `make darwin` | Build for macOS. |
| `make windows` | Build for Windows. |
| `make webapp` | Build only the WASM web app. |
| `make package` | Build the `exocomp` and `exocomp-programs` Arch and Debian packages into `build/packages`. |
| `make lint` | Run the codestyle linter for `source/`. |
| `make lint-toolchain` | Run the codestyle linter for `toolchain/`. |
| `make test` | Run the `source/` unit tests. |
| `make test-toolchain` | Run the `toolchain/` module tests. |
| `make test-integration` | Check for and start a local llama-server. The test steps are still incomplete. |
| `make install` | Install the host-platform exocomp binaries and, on Linux and macOS, the cached agent programs into `/opt/exocomp-programs/bin`. |
| `make clean` | Remove generated assets and `build/<operating-system>/`. |

Cross-build another architecture with `ARCH`:

```bash
make linux ARCH=arm64;
```

## Build and Cache

`ClonePrograms` checks out every pinned tag below `vendor/`. `BuildPrograms`
builds each entry into the cache and copies it into the `programs_dir` argument:

```text
build/cache/<operating-system>/<architecture>/<name>
```

A cached binary is reused when its sidecar `.version` file matches the pinned
manifest version. A missing or stale entry is built lazily with
`GOOS=<operating-system>`, `GOARCH=<architecture>` and `CGO_ENABLED=0`.

The installer passes `installer/assets/programs` so it embeds the correct
platform and architecture. The packaging command passes the staging directory
that becomes `/opt/exocomp-programs/bin`. `make install` copies the host
platform cache into `/opt/exocomp-programs/bin` and fails when a cached program
is missing or stale, so run `make` (or `make linux`) first. Exocomp's own
binaries are rebuilt on every make invocation and written under
`build/<operating-system>/`.

`make clean` removes generated assets and `build/<operating-system>/` but leaves
`build/cache/` intact. Remove `build/cache/<operating-system>/<architecture>/`
manually to force a full program rebuild.

## Packaging

`make package` builds two Arch packages with `makepkg` and two Debian
packages with `ar`. The version defaults to `YYYY.MM.DD` and can be
overridden with `VERSION`; `PKGREL` sets the Arch release and Debian revision.

```bash
make package VERSION=2026.12.01 PKGREL=1;
```

Use `PACKAGE_OUT=/path/to/output` to write the packages somewhere other than
`build/packages`.

The packages use a split install layout:

- `exocomp` installs `exocomp`, `exocomp-agent`, `exocomp-sandbox`,
  `exocomp-web` and `agimus` into `/usr/local/bin`.
- `exocomp-programs` installs the 27 bundled programs into
  `/opt/exocomp-programs/bin`.
- `exocomp` adds `/opt/exocomp-programs/bin` to its own `PATH` at startup.
  The programs do not shadow native commands in the user's shell.

`make install` uses the same split layout on Linux and macOS: the exocomp
binaries go into `/usr/bin` or `/usr/local/bin`, and the cached agent programs
go into `/opt/exocomp-programs/bin`.

`EXOCOMP_PROGRAMS` overrides the directory that is prepended to `PATH`. It is
read by `exocomp`, `exocomp-agent`, `exocomp-web` and `agimus`; the directory is
only added when it exists. This is useful for development builds:

```bash
EXOCOMP_PROGRAMS="$PWD/build/cache/linux/amd64" exocomp terminal;
```

The override changes only the exocomp process tree and never the user's shell
`PATH`.

The OS-native dependencies are declared per ecosystem in
[`native-packages/`](../toolchain/native-packages/): `archlinux.json` and
`debian.json`. Adding another packaging ecosystem means adding another file.

Each file is keyed by native package name. Each entry lists the commands it
provides and which of our packages require or optionally use it:

```json
{
	"coreutils": {
		"commands": ["nohup"],
		"required-by": ["exocomp-programs"],
		"description": "Background process helper used by amass"
	},
	"gopls": {
		"commands": ["gopls"],
		"optional-by": ["exocomp"],
		"description": "Go language server"
	}
}
```

`required-by` becomes a hard dependency. `optional-by` becomes `optdepends` on
Arch and `Suggests` on Debian.

`exocomp` optionally depends on `exocomp-programs` through Arch `optdepends`
and Debian `Suggests`. `Provides` and `Conflicts` are deliberately omitted:
the bundled programs live outside the system `PATH`, so advertising them as
distro package replacements would be misleading.

## Adding a Program

1. Add a pinned manifest entry.
2. Add the binary to the relevant `allowed-programs` list in
   `source/harnesses/*.yaml`.
3. Rebuild with `make`.

## Gobuster

Gobuster `v3.8.2` is pinned in `toolchain/programs.json` and allowed for the
`webscanner` role. Agents run it directly with `-o results.txt`. `assets.Import`
parses the text lines into `endpoint` assets and keeps the status and size
properties from each line.

## Additional Programs

The manifest also pins `ffuf`, `gitleaks`, `gosec`, `grpcurl` and
`fingerprintx`. They are standalone Go programs and build with
`CGO_ENABLED=0`.

- `ffuf` writes JSON with `-of json`; `assets.Import` reads it with
  `format="ffuf"`.
- `gitleaks` and `gosec` write SARIF; `findings.Import` reads it with
  `format="sarif"`.
- `fingerprintx` writes JSONL; `assets.Import` reads it with
  `format="fingerprintx"`.
- `grpcurl` output is bound as evidence directly.

`gosec` is pinned to `v2.22.0`, the newest release without the AI SDK
dependencies. `fingerprintx` is archived upstream and pinned exactly.

## pwettify

`pwettify` `v0.0.1` is pinned in `toolchain/programs.json` and allowed for the
`reverser` role. It is the standalone malware reverse-engineering prettifier
from [`cookiengineer/pwettify`](https://github.com/cookiengineer/pwettify) and
is released under AGPL-3.0. The existing packaging metadata stage copies its
license alongside the other bundled programs.

- `pwettify format <path>` prints a prettified text-like file to stdout and
  refuses container formats.
- `pwettify unwrap <path>` extracts containers into the current working
  directory. Archives and encoded payloads are decoded recursively, with
  `_pwettified` output paths and raw binary entries left untouched.
- If an unwrap target already exists, pass `--overwrite` only for a dedicated
  disposable analysis directory; otherwise the command prompts interactively.
- The reverser materializes samples under `./work`, preserves original evidence,
  and runs `pwettify` on copies inside the sandbox.
