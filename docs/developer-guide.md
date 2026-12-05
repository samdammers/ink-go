# Developer Guide: Workflow & Testing

This guide is for developers contributing to `ink-go`. It covers how to build, test, and debug the engine.

## Prerequisites

- **Go 1.27+**: The version declared in `go.mod`.
- **Git**: For version control.

## Building

The project is a standard Go module.

```bash
# Build the core library
go build ./ink/...

# Build the CLI tool
go build -o ink-player ./cmd/ink-cli
```

## Testing

Reliability is paramount for a runtime engine. We use two types of tests:

### 1. Unit & Integration Tests

These are Go tests located in the `test/` directory.

```bash
# Run all tests
go test ./test/...

# Run a specific persistence test (useful for Save/Load work)
go test ./test/persistence_test.go
```

### 2. Conformance Tests (`conformance_*_test.go`)

This is the most critical suite. It is a translation of the conformance tests of the reference Java runtime, [blade-ink-java](https://github.com/bladecoder/blade-ink-java) (`conformance-tests/src/test/java/com/bladecoder/ink/runtime/test`), which in turn mirror the standard ink runtime tests.

- Each Java test class is one top-level Go test (`BasicTextSpecTest` is `TestBasicTextSpec`) and each `@Test` method is one subtest with the Java method name.
- The expected output is copied from the Java tests, not derived from this runtime.
- The Java tests compile `inkfiles/<area>/<name>.ink`; the Go tests load the precompiled `test/testdata/<area>/<name>.ink.json` that sits next to the same source. A few sources have no compiled fixture, and those specs are skipped.

**Known gaps.** A spec that the runtime does not pass is listed, with the reason, in `knownGaps` in `test/conformance_gaps_test.go`, and is skipped so that the build stays green while the gap stays visible. The list is empty at present: every spec in the suite passes.

The suite holds every test of the upstream conformance suite. A handful are skipped, each with its reason: those whose compiled fixture is missing from `test/testdata`, and the profiler test, because the profiler is not ported.

```bash
# What passes and what is skipped, with reasons
go test ./test/ -run 'Spec|TestMisc' -v

# Run the known gaps too, to see how they fail or to find entries to remove
INK_CONFORMANCE_ALL=1 go test ./test/ -run 'Spec|TestMisc'
```

When a change makes a spec pass, remove its entry from `knownGaps` in the same change. Never add an entry to make a failing change go green: a spec that passed and now fails is a regression.

`TestAllFixturesLoad` separately checks that every compiled story in `test/testdata` can be loaded.

When tracking upstream changes, import new tests and fixtures from the reference implementation.

**If you break a conformance test, you have broken compatibility with standard Ink.**

## Debugging Tips

### Tracing Execution

Since the engine runtime is a tight loop (`step()`), debugging can be verbose.

1.  **Breakpoints**: Set a breakpoint in `ink/story.go` inside the `Continue()` method.
2.  **Inspect State**:
    - `story.state.CurrentPointer`: Where are we absolutely?
    - `story.state.CurrentPointer.Resolve()`: What instruction is this?
    - `story.state.EvaluationStack`: What values are currently waiting to be operated on?

### Common Issues

- **"Stack Empty" Panic**: Usually means a mismatch between `EvalStart` and `EvalEnd` markers, or a DTO persistence failure dropping stack items.
- **Missing Text**: Check if a `Glue` (`<>`) object accidentally consumed a newline you expected.
- **Variable Mismatch**: Use `story.State().VariablesState.GetVariableWithName("x")` to inspect values at runtime.

## Adding Features

1.  **Porting**: If porting a feature from C#, start by finding the equivalent class in the C# source (e.g., `Story.cs`).
2.  **DTOs**: If existing state fields change, **you must update `persistence_dto.go`**. Adding a field to `StoryState` without adding it to the DTO means it won't be saved!

## Releasing

Versions, tags and the changelog are produced by [release-please](https://github.com/googleapis/release-please) from the commit messages on `main`. Nobody tags by hand.

- Each push to `main` updates a pull request named `chore(main): release X.Y.Z`. It holds the next version number and the new `CHANGELOG.md` entries.
- Merging that pull request creates the `vX.Y.Z` tag and the GitHub release. Until then nothing is tagged.
- The version is worked out from the [Conventional Commits](https://www.conventionalcommits.org/) types since the last release: `fix:` gives a patch release, `feat:` a minor one, and a `!` after the type or a `BREAKING CHANGE:` footer a major one. `docs:`, `test:`, `chore:` and `ci:` commits do not cause a release.
- Pull requests are squash-merged, so the pull request **title** becomes the commit message. That title is what has to follow the convention.
- When `develop` is merged into `main`, use **Rebase and merge**. A squash would turn every change on `develop` into one commit and the changelog into one line.
- A major version needs more than a commit marker: Go requires the module path to end in `/v2` (and so on) from v2.0.0, and release-please does not rename the module. Change the path in `go.mod` and the imports in the same release.
