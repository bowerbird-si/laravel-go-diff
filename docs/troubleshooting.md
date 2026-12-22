# Troubleshooting

Diagnose common configuration errors, unexpected empty diffs, EOF newline markers, line-ending warnings, and Laravel context failures.

## `NewStrictUnifiedDiffOutputBuilder` returns `ErrConfiguration`

- **Symptom:** `Option "fromFile" must be a string, got "<null>".` or `Option "toFile" must be a string, got "<null>".`
- **Cause:** Neither `WithHeader` nor both `WithFromFile` and `WithToFile` were supplied.
- **Fix:** Pass both `diff.WithFromFile(...)` and `diff.WithToFile(...)`, or pass `diff.WithHeader(...)` (which may be `""` to omit the header).

- **Symptom:** `Option "contextLines" must be an int >= 0` or `Option "commonLineThreshold" must be an int > 0`.
- **Cause:** `WithContextLines` was negative or `WithCommonLineThreshold` was `<= 0`.
- **Fix:** Pass `contextLines >= 0` and `commonLineThreshold >= 1`.

## `Differ.Diff` returns an empty string

- **Symptom:** `differ.Diff(a, b)` returns `""` even though `WithFromFile` and `WithToFile` were configured.
- **Cause:** `StrictUnifiedDiffOutputBuilder` intentionally returns `""` when both inputs are identical (or when `entries` is empty). `Differ.Diff` also returns `""` if called on a `nil` `*Differ` or with a `nil` `OutputBuilder`.
- **Fix:** Treat `""` as "no differences". If you always want the header even for identical inputs, use `NewDiffOnlyOutputBuilder`.

## `\ No newline at end of file` appears in output

- **Symptom:** Strict unified diffs include `\ No newline at end of file` after the last line.
- **Cause:** At least one input lacks a trailing `\n` (including lines ending in bare `\r`). This marker is required by `patch(1)` and `git apply`.
- **Fix:** Pass `diff.WithEmitNoLineEndEOFWarning(false)` (or set `DIFF_EMIT_NO_LINE_END_EOF_WARNING=false`) when formatting non-file string comparisons.

## `#Warning: Strings contain different line endings!` is missing or unexpected

- **Symptom:** Comparing CRLF (`\r\n`) and LF (`\n`) strings does not show the warning in strict unified output, or shows it unexpectedly in `DiffOnlyOutputBuilder`.
- **Cause:** `Differ.DiffToArray` always prepends a `DiffLineEndWarning` entry when both sides contain line breaks and their sets of line break styles differ. `DiffOnlyOutputBuilder` always renders it; `StrictUnifiedDiffOutputBuilder` suppresses it by default to stay `patch`-compatible.
- **Fix:** Toggle `diff.WithEmitDiffLineEndWarning(true)` (or `DIFF_EMIT_DIFF_LINE_END_WARNING=true`) when you want the warning rendered in unified diffs.

## Bare `\r` inside a string does not split lines

- **Symptom:** `"A\rB\n"` is treated as a single line by `Differ.Diff` instead of two lines.
- **Cause:** This matches PHP 8.4/8.5 PCRE2's `preg_split('/(.*\R)/', ...)` used by `sebastian/diff` 9.0.1, where `.*` is auto-possessified before `\R` and splits only after `\n`.
- **Fix:** Normalize legacy CR-only text to `\n` before calling `Differ.Diff`, or split lines yourself and call `Differ.DiffLines`.

## `Chunk.Start()` or `Chunk.End()` is one lower than expected

- **Symptom:** A hunk header such as `@@ -0,0 +1,2 @@` or `@@ -49,0 +49,0 @@` reports a line number one lower than the target position.
- **Cause:** In unified diff format, when `StartRange()` or `EndRange()` is `0`, `Start()` or `End()` denotes the line immediately before the insertion or deletion point.
- **Fix:** Check `chunk.StartRange() == 0` / `chunk.EndRange() == 0` when mapping parsed hunks back to 1-based line numbers.

## `laraveldiff.From(ctx)` panics

- **Symptom:** Panic when calling `laraveldiff.From(ctx)`, `laraveldiff.Diff(ctx, ...)`, or `laraveldiff.Parse(ctx, ...)`.
- **Cause:** Either `laraveldiff.New()` was not added to `laravel.Options.Packages`, or `ctx` was not derived from `app.Context(...)` or a Laravel request context.
- **Fix:** Register `laraveldiff.New()` in `laravel.Options.Packages` and pass the request context (`r.Context()`) or `app.Context(ctx)`.

## Slow diffs on large, completely disjoint inputs

- **Symptom:** Diffing two very large inputs that share almost no lines takes noticeable CPU time.
- **Cause:** Myers' linear-space algorithm runs in `O((N + M) · D)` time, where `D` is the edit distance (quadratic when `N` and `M` share nothing). Like PHP's `sebastian/diff`, `Differ` imposes no built-in input limit.
- **Fix:** Bound input byte length or line count before calling `Differ.Diff` when diffing untrusted or very large files.
