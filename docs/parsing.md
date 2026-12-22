# Parsing diffs

Parse unified diffs from `git diff`, `diff -u`, or `StrictUnifiedDiffOutputBuilder` into structured `Diff`, `Chunk`, and `Line` values.

## Basic parsing

`Parser` has a zero value ready to use and is safe for concurrent calls:

```go
patch := "--- a/config.toml\n+++ b/config.toml\n@@ -1,2 +1,2 @@\n mode = \"dev\"\n-debug = true\n+debug = false\n"
diffs := diff.NewParser().Parse(patch)
```

Each returned `diff.Diff` represents one file pair:

- `From()` and `To()` return the file labels extracted from `---` and `+++` headers (stripping surrounding quotes and tab-separated timestamps).
- `Chunks()` allocates and returns a deep copy of the `[]diff.Chunk` slice on every call; prefer `All()` to iterate index/chunk pairs with `range` without cloning the outer slice.
- `SetChunks(chunks)` replaces the chunks on a `*diff.Diff`.

Each `diff.Chunk` represents one `@@ -start,startRange +end,endRange @@` hunk:

- `Start()`, `StartRange()`, `End()`, and `EndRange()` return the parsed integers. When a range is omitted (`@@ -50 +50 @@`), it defaults to `1`.
- When a range is `0` (`@@ -49,0 +49,0 @@`), `Start()` or `End()` is the line number immediately before the insertion or deletion point, matching GNU `diff` and PHP's `sebastian/diff`.
- `Lines()` allocates and returns a cloned slice of `diff.Line` values on every call; prefer `All()` to iterate index/line pairs with `range` without copying the line slice.
- `SetLines(lines)` replaces the lines on a `*diff.Chunk`.

Each `diff.Line` represents one line inside a hunk:

- `Content()` returns the line text without its leading `+`, `-`, or space prefix.
- `Type()` returns `LineAdded` (`1`), `LineRemoved` (`2`), or `LineUnchanged` (`3`).
- `IsAdded()`, `IsRemoved()`, and `IsUnchanged()` provide predicate helpers.

## Header-like content lines

Matching `sebastian/diff` 9.0.1, `Parser` tracks the remaining original and target line counts declared by each `@@` hunk header. Inside an active hunk, content lines starting with `---`, `+++`, or `diff --git` (for example SQL comments removed or added inside a migration) are preserved as hunk lines instead of being dropped or split into false file diffs.

If a hunk ends early (fewer lines than announced) and a non-diff line such as `diff --git ...` appears, the parser resets the counters and continues cleanly with the next file.

## Timestamps, quoted paths, and line endings

- Quoted filenames containing spaces (`--- "a/Dir One/File Two.txt"  2026-01-15 ...`) are unquoted to `a/Dir One/File Two.txt`.
- Unquoted filenames with tab-separated timestamps (`--- old.txt\t2026-01-15 ...`) stop at the tab character.
- The input is read as UTF-8 text. A file name ends at the first tab, quote, line break or NEL (U+0085); no other character ends or splits it. PHP's `Parser` matches bytes and cuts a name at the byte `0x85`, which also occurs inside characters such as `內`, and returns invalid UTF-8 there. `From()` and `To()` always hold valid UTF-8.
- `Parser.Parse` accepts LF (`\n`), CRLF (`\r\n`), and CR (`\r`) line breaks.
- `\ No newline at end of file` markers inside a hunk do not decrement hunk line counts and are parsed as `LineUnchanged` entries with their literal content, matching PHP's `Parser`.
