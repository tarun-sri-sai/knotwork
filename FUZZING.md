# Fuzzing

Knotwork uses Go's native `go test -fuzz` framework to continuously test the parser, domain logic, repository adapter, and CLI.

## Fuzz Targets

### Parser (`internal/core/adapters/git/`)

Tests the todo file parser against malformed, unicode, binary, and edge-case inputs.

```bash
go test -fuzz=FuzzParseTodo -fuzztime=30s ./internal/core/adapters/git/
```

**What it tests:** `ParseTodo()` function.

### Domain Logic (`internal/core/domain/`)

Tests core domain functions that analyze task data.

```bash
# Task statistics analysis
go test -fuzz=FuzzGetTaskStats -fuzztime=30s ./internal/core/domain/

# Minimum days filtering
go test -fuzz=FuzzGetTasksByMinDays -fuzztime=30s ./internal/core/domain/

# Task info between date range
go test -fuzz=FuzzGetTaskInfoBetween -fuzztime=30s ./internal/core/domain/

# Finished tasks between date range
go test -fuzz=FuzzGetFinishedTaskInfoBetween -fuzztime=30s ./internal/core/domain/

# Abandoned tasks between date range
go test -fuzz=FuzzGetAbandonedTaskInfoBetween -fuzztime=30s ./internal/core/domain/
```

**What they test:** Internal domain functions that calculate task statistics, filter by duration, and produce task info summaries.

### Repository (`internal/core/adapters/git/`)

Tests the repository layer's task date-range filtering with encoded commit histories.

```bash
go test -fuzz=FuzzGetTasksBetween -fuzztime=30s ./internal/core/adapters/git/
```

**What it tests:** `GetTasksBetween()` function via a mock repository implementation.

### CLI (`cmd/knotwork-cli/`)

Tests the CLI's `todos` command input handling with varied date ranges, min-days, and task types.

```bash
go test -fuzz=FuzzTodos -fuzztime=30s ./cmd/knotwork-cli/
```

**What it tests:** `Todos()` function with a mock repository, covering valid inputs, invalid dates, negative min-days, and unknown task types.

## Corpus Storage

By default, `go test -fuzz` stores seed corpus and failure files in `testdata/fuzz/<FuzzName>/` adjacent to the test file.

To centralize seed corpus at the project root (`.fuzz/`), set `GO_FUZZ_CORPUS=.fuzz`:

```bash
GO_FUZZ_CORPUS=.fuzz go test -fuzz=FuzzParseTodo -fuzztime=30s ./internal/core/adapters/git/
```

With this setting, seed inputs are read from and written to `.fuzz/` at the project root. Failure files from crashes are still written to `testdata/fuzz/<FuzzName>/`.

Corpus is listed in `.gitignore` and not tracked by Git. The corpus accumulates over runs, so running fuzz targets locally benefits from previously discovered inputs.

### Corpus Locations Summary

| Location | Contents |
|---|---|
| `testdata/fuzz/<Name>/` | Seed corpus + failure files (default, per-package) |
| `.fuzz/` (optional) | Centralized seed corpus when `GO_FUZZ_CORPUS=.fuzz` |

To view corpus files:

```bash
# Default location (per-package)
ls internal/core/adapters/git/testdata/fuzz/
ls internal/core/domain/testdata/fuzz/
ls cmd/knotwork-cli/testdata/fuzz/

# Centralized location
ls .fuzz/
```

## Recommended `-fuzztime` Values

| Duration    | Use Case                      |
|-------------|-------------------------------|
| 10s         | Quick verification / CI       |
| 30s         | Local development iteration   |
| 5m          | Thorough local exploration    |
| 30m+        | Nightly CI fuzz runs          |

## Seed Corpus

Each fuzz target ships with seed inputs covering:

- **Parser:** well-formed todo blocks, malformed blocks, unicode/emoji, binary data, empty strings, deep nesting
- **Domain:** zero tasks, single task, many tasks, random dates
- **Repository:** random histories, empty history, single commit
- **CLI:** valid inputs, invalid dates, negative min-days, unknown task types, long strings

## Running All Fuzzers

For convenience, run all fuzz targets in a loop:

```bash
targets=(
  "FuzzParseTodo -fuzztime=30s ./internal/core/adapters/git/"
  "FuzzGetTaskStats -fuzztime=30s ./internal/core/domain/"
  "FuzzGetTasksByMinDays -fuzztime=30s ./internal/core/domain/"
  "FuzzGetTaskInfoBetween -fuzztime=30s ./internal/core/domain/"
  "FuzzGetFinishedTaskInfoBetween -fuzztime=30s ./internal/core/domain/"
  "FuzzGetAbandonedTaskInfoBetween -fuzztime=30s ./internal/core/domain/"
  "FuzzGetTasksBetween -fuzztime=30s ./internal/core/adapters/git/"
  "FuzzTodos -fuzztime=30s ./cmd/knotwork-cli/"
)

for t in "${targets[@]}"; do
  echo "=== Fuzzing: $t ==="
  GO_FUZZ_CORPUS=.fuzz go test -fuzz="$t" 2>/dev/null || true
done
```
