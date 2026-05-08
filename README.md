![Banner](img/banner.png)

# bump

bump is a zero-config CLI for incrementing known version fields in a repository.

It scans from the nearest Git root, updates every supported version field it
finds, and fails before writing if a recognized version value is invalid.

## Install

Prerequisites:

- Go 1.26+
- Git

Linux / macOS:

```sh
git clone https://github.com/nilsgs/bump.git
cd bump
./install.sh
```

Windows PowerShell:

```powershell
git clone https://github.com/nilsgs/bump.git
cd bump
.\install.ps1
```

The installer builds from source, copies `bump` to `~/.bump/bin`, and updates
your user `PATH` where supported.

## Quick Start

```sh
bump
bump --minor
bump --major
bump --commit
```

## Usage

Use `--help` for the full command surface:

```sh
bump --help
```

Common examples:

```sh
bump           # patch bump
bump --minor   # minor bump
bump --major   # major bump
bump --commit  # bump and create a git commit
```

Supported files include `VERSION`, `.curriculum`, `package.json`, `*.csproj`,
and `Directory.Build.props`. Missing fields are ignored. Invalid recognized
version fields fail the run before any file is written.

## Development

Prerequisites:

- Go 1.26+
- Task v3: <https://taskfile.dev/docs/installation>
- Docker or Podman for `task smoke` and `task ci`

Common tasks:

```sh
task test     # run native Go tests
task build    # build the local binary into dist/
task install  # build and copy the binary to the user install directory
task smoke    # run Smoko specs
task ci       # run test, build, and smoke
task cross    # build the full OS/architecture matrix into dist/
task clean    # remove dist/
```

Smoke specs use tags for focused runs, for example `smoko run specs/ --tag failure`.

The version is read from `VERSION` and stamped into the binary at build time.

## License

MIT. See [LICENSE](LICENSE).
