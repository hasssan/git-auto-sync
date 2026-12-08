# Repository Guidelines

## Project Structure and Module Organization

This repository is a Go module (`github.com/GitJournal/git-auto-sync`) that provides a command-line tool for synchronizing Git repositories.

- `main.go` and `daemon.go` define the primary `git-auto-sync` CLI.
- `daemon/main.go` is the background daemon executable.
- `common/` contains synchronization, Git, ignore-rule, service, and platform-specific notification logic.
- `common/config/` owns repository configuration and its versioned format.
- `common/testdata/` holds Git repository fixtures used by tests. Preserve fixture layout and `.gitted` directories, which tests rename to `.git`.
- `completions/` contains shell completion scripts.

Keep reusable behavior in `common` rather than adding it to a command entry point. Put OS-specific implementations in files with Go platform suffixes such as `*_darwin.go`.

## Build, Test, and Development Commands

- `go test ./...`: run all package tests.
- `go vet ./...`: run Go static checks.
- `make test`: run the repository test suite.
- `make lint`: run `golangci-lint run` when `golangci-lint` is installed.
- `go run . sync`: run the CLI from a Git repository during development.
- `make install`: install the CLI and build/install the daemon binary.

Run `gofmt -w` on changed Go files before submitting a change. Do not manually edit `go.sum`. Use Go tooling when dependencies change.

## Coding Style and Naming Conventions

Use standard Go formatting, tabs for indentation, and idiomatic package naming. Exported identifiers use `PascalCase`, while unexported identifiers use `camelCase`. Keep command-facing names lowercase and hyphenated where appropriate, for example `git-auto-sync` and `daemon status`.

Return contextual errors and preserve the existing `tracerr.Wrap` pattern at command boundaries. Avoid introducing broad cross-package state.

## Testing Guidelines

Tests use Go's `testing` package and `gotest.tools/v3/assert`. Name test functions `Test_<Behavior>`, as in `Test_NoChanges`. Add or extend a fixture under `common/testdata/<scenario>/` for behavior that depends on repository state, then test through the relevant `common` API. Run `go test ./...` before opening a pull request.

## Commit and Pull Request Guidelines

Recent history favors short, imperative subjects, often scoped by intent, such as `fix: sonoma cannot run daemon`, `config: Add v1`, or `Detect repo in subdir`. Keep commits focused and avoid unrelated formatting changes.

Pull requests should explain the user-visible behavior, identify affected commands or platforms, link related issues when available, and include test results. Add terminal output or screenshots only when a CLI or documentation change needs clarification.
