# Output builders

Configure `StrictUnifiedDiffOutputBuilder`, `DiffOnlyOutputBuilder`, or implement `OutputBuilder` to control how `Differ` formats edit scripts.

`Differ` splits inputs into lines, computes an edit script with `MyersDiff`, detects unmatched line endings, and hands the resulting `[]Entry` slice to an `OutputBuilder`.

## Strict unified diffs

`NewStrictUnifiedDiffOutputBuilder` matches PHP's `StrictUnifiedDiffOutputBuilder` and produces hunks compatible with `patch(1)` and `git apply`. When both inputs are identical, `GetDiff` returns an empty string `""`.

You must provide either `WithHeader` or both `WithFromFile` and `WithToFile`. Omitting them, setting `WithContextLines` below `0`, or setting `WithCommonLineThreshold` to `0` or less returns a `*ConfigurationError` matching `diff.ErrConfiguration`.

| Option | Default | PHP option | Description |
| --- | --- | --- | --- |
| `WithFromFile(name)` | required* | `fromFile` | Label for `--- <name>` (ignored when `WithHeader` is set) |
| `WithFromFileDate(date)` | unset | `fromFileDate` | Tab-separated timestamp appended to `--- <name>` |
| `WithToFile(name)` | required* | `toFile` | Label for `+++ <name>` (ignored when `WithHeader` is set) |
| `WithToFileDate(date)` | unset | `toFileDate` | Tab-separated timestamp appended to `+++ <name>` |
| `WithHeader(header)` | unset | `header` | Verbatim header; takes precedence over file labels, even when `""` |
| `WithAddLineNumbers(bool)` | `true` | `addLineNumbers` | Render `@@ -from,range +to,range @@` when `true`, or `@@ @@` when `false` |
| `WithCollapseRanges(bool)` | `true` | `collapseRanges` | Omit `,1` on single-line ranges (`@@ -1 +1 @@`) |
| `WithCommonLineThreshold(int)` | `6` | `commonLineThreshold` | Consecutive unchanged lines required to end a hunk (must be `> 0`) |
| `WithContextLines(int)` | `3` | `contextLines` | Unchanged context lines kept around each change (must be `>= 0`) |
| `WithEmitDiffLineEndWarning(bool)` | `false` | `emitDiffLineEndWarning` | Emit ` #Warning: Strings contain different line endings!` when inputs mix endings |
| `WithEmitNoLineEndEOFWarning(bool)` | `true` | `emitNoLineEndEofWarning` | Emit `\ No newline at end of file` when a final line has no trailing `\n` |

\* Required unless `WithHeader` is provided.

### PHPUnit-style output

In `sebastian/diff` 9.0, `UnifiedDiffOutputBuilder` was removed and merged into `StrictUnifiedDiffOutputBuilder`. Reproduce PHPUnit-style diffs by disabling line numbers and enabling the line-ending warning:

```go
builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
	diff.WithFromFile("Original"),
	diff.WithToFile("New"),
	diff.WithAddLineNumbers(false),
	diff.WithEmitDiffLineEndWarning(true),
)
```

### Handling configuration errors

Match invalid option errors with `errors.Is(err, diff.ErrConfiguration)` or inspect `*diff.ConfigurationError` for `Option`, `Expected`, and `Got`:

```go
_, err := diff.NewStrictUnifiedDiffOutputBuilder(
	diff.WithFromFile("a.txt"),
	diff.WithToFile("b.txt"),
	diff.WithContextLines(-1),
)
if errors.Is(err, diff.ErrConfiguration) {
	// Option "contextLines" must be an int >= 0, got "integer#-1".
}
```

## Diff-only output

`NewDiffOnlyOutputBuilder` emits only added (`+`), removed (`-`), and line-ending warning lines, omitting unchanged context and hunk headers.

- Default header is `diff.DefaultHeader` (`"--- Original\n+++ New\n"`).
- Pass `diff.WithDiffOnlyHeader("")` to omit the header.
- Unlike `StrictUnifiedDiffOutputBuilder`, `DiffOnlyOutputBuilder` still emits a non-empty header when both inputs are identical.

```go
differ := diff.NewDiffer(diff.NewDiffOnlyOutputBuilder(
	diff.WithDiffOnlyHeader(""),
))
out := differ.Diff("keep\nold\n", "keep\nnew\n")
// -old\n+new\n
```

## Custom output builders

Implement `diff.OutputBuilder` to produce custom summaries, HTML, or JSON from the raw `[]diff.Entry` script:

```go
type OutputBuilder interface {
	GetDiff(entries []Entry) string
}
```

Every `Entry` carries `Line string` and `Op` (`Old`, `Added`, `Removed`, `DiffLineEndWarning`, or `NoLineEndEOFWarning`). See the [Cookbook](cookbook.md) for a complete custom builder example.

## Laravel for Go environment variables

When using `laraveldiff.New()`, every built-in builder option can be configured via `DIFF_*` environment variables:

| Variable | Default | Notes |
| --- | --- | --- |
| `DIFF_BUILDER` | `strict_unified` | `strict_unified` or `diff_only` |
| `DIFF_FROM_FILE` | `Original` | Used by `strict_unified` when `DIFF_HEADER` is unset |
| `DIFF_FROM_FILE_DATE` | unset | Optional tab-separated date for `---` |
| `DIFF_TO_FILE` | `New` | Used by `strict_unified` when `DIFF_HEADER` is unset |
| `DIFF_TO_FILE_DATE` | unset | Optional tab-separated date for `+++` |
| `DIFF_HEADER` | unset | Verbatim header override (empty string omits header) |
| `DIFF_ADD_LINE_NUMBERS` | `true` | Boolean |
| `DIFF_COLLAPSE_RANGES` | `true` | Boolean |
| `DIFF_COMMON_LINE_THRESHOLD` | `6` | Integer `> 0` |
| `DIFF_CONTEXT_LINES` | `3` | Integer `>= 0` |
| `DIFF_EMIT_DIFF_LINE_END_WARNING` | `false` | Boolean |
| `DIFF_EMIT_NO_LINE_END_EOF_WARNING` | `true` | Boolean |
