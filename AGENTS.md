# bump Agent Notes

## Layout

- `src/main.go`: CLI entry point.
- `src/cmd/`: Cobra root command and CLI flags.
- `src/internal/`: version discovery, parsing, update, and git commit behavior.
- `specs/`: Smoko smoke specs.

## Build And Test

Use Task targets for normal validation:

```sh
task test
task build
task smoke
task ci
```

Raw Go fallback for focused debugging:

```sh
cd src
go test ./... -v -count=1
```

## Smoke Tests

Smoke specs live under `specs/` and are run with Smoko:

```sh
task smoke
```

`.smokorc` owns the image build. Do not duplicate Docker build commands in Task
or docs unless the project workflow changes.

## Constraints

- `bump` is intentionally zero-config.
- Keep the default behavior as a patch bump.
- Missing supported files or fields are ignored.
- Invalid recognized version fields must fail before any file is written.
- The `--commit` flag should create a git commit only after a successful bump.

## Documentation

- Keep `README.md` as the concise user and developer front door.
- Add `docs/usage.md` only if common README examples are no longer enough.
- Keep Markdown docs ASCII-only unless a non-ASCII character is deliberate.

## Versioning

The version comes from `VERSION` and is stamped into builds by the Task build
scripts.
