# Codex Session Bridge (csb)

CSB aims to diagnose local Codex session compatibility when switching between GPT and DeepSeek. The current CLI provides help and build information only. It does not open Codex data, contact model services or replay tools.

## Build and run

Use Go 1.25 or later and Make.

```sh
make build
bin/csb --help
bin/csb help version
bin/csb version
bin/csb version --format json
```

The standalone binary is built with CGO disabled. Development builds report `dev`. For a release, set `VERSION` to the SemVer 2.0.0 version. Make records the current short commit and UTC build time. Override `COMMIT` and `BUILD_TIME` for reproducible metadata.

## CLI conventions

- Results go to stdout. Diagnostics go to stderr. Use `--format text` (default) or `--format json` for version information. Help always uses plain text, including with `--format json`. Unknown help topics are rejected.
- `--log-level` accepts `debug`, `info` (default), `warn` or `error`. Raw arguments and underlying error details are omitted.
- `--codex-home` is reserved for upcoming session commands. Help and version ignore it.
- Exit codes are 0 for success, 1 for execution or stdout write failure, 2 for invalid usage and 130 for cancellation via Ctrl+C. Discard incomplete output after a write failure.

## Development

See the [architecture guide](docs/architecture.md) for dependency and cancellation rules. Follow the [CLI extension guide](docs/cli.md) when adding or changing commands.

Before every commit, including documentation-only changes, run `make fmt`, review the diff, then run `make vet test build`. Use `make clean` to remove the binary. See [AGENTS.md](AGENTS.md) for branch, PR and release rules.
