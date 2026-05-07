# `bump` - Zero-config version bumps for repos

`bump` finds known version fields in a repository and increments them in place. It is convention-based by design: no config file, no subcommands, and patch bumps by default.

## Features

- Zero-config repo scanning from the nearest `.git` root
- Patch bump by default, with `--minor` and `--major` overrides
- Optional `--commit` / `-c` flag to create a git commit after a successful bump
- Supports common version locations out of the box
- Refuses to guess when a recognized version field is invalid
- Updates every supported version field it finds, even when files currently disagree

## Supported file types

`bump` scans for these files recursively:

- `VERSION`
- `.curriculum`
- `package.json`
- `*.csproj`
- `Directory.Build.props`

Supported fields:

- `VERSION`: entire file content
- `.curriculum`: top-level JSON `version`
- `package.json`: top-level JSON `version`
- `*.csproj` and `Directory.Build.props`: XML `<Version>`, `<VersionPrefix>`, and `<PackageVersion>` as SemVer, plus `<AssemblyVersion>` and `<FileVersion>` as four-part numeric versions

Only existing recognized fields with a valid supported format are updated. Missing fields are ignored. A malformed supported file or an invalid recognized version value causes the run to fail before any files are written.

## Usage

```bash
bump
bump --minor
bump --major
bump --commit
```

Example output:

```text
VERSION (version): 0.1.0 -> 0.1.1
src/app/package.json (version): 2.4.9 -> 2.4.10
Updated 2 version fields in 2 files.
```

## Installation

```bash
./install.sh
.\install.ps1
```

## Development

Prerequisites:

- Go 1.26+
- Task v3, installed from the official instructions: <https://taskfile.dev/docs/installation>
- Docker or Podman for `task smoke` and `task ci`

```bash
task test     # native Go tests
task build    # build local binary into dist/
task install  # copy dist/bump to ~/.bump/bin
task smoke    # run Smoko specs; .smokorc builds the test image
task ci       # run test, build, and smoke
task cross    # build the full OS/architecture matrix into dist/
task clean    # remove dist/
```

Equivalent native Go test command for debugging Task itself:

```bash
cd src && go test ./... -v -count=1
```

Build metadata is read from the root `VERSION` file and injected with `-ldflags`, matching the pattern used in the reference tools in this workspace.
