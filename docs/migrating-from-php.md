# Migrating from PHP

Map PHP `sebastian/diff` 9.0.1 classes, methods, options, and exceptions to `laravel-go-diff`, and review deliberate differences.

## API mapping

| PHP (`sebastian/diff` 9.0.1) | Go (`github.com/bowerbird-si/laravel-go-diff`) |
| --- | --- |
| `new Differ($builder)` | `diff.NewDiffer(builder)` |
| `$differ->diff(string $from, string $to)` | `differ.Diff(from, to)` |
| `$differ->diff(array $from, array $to)` | `differ.DiffLines(from, to)` |
| `$differ->diffToArray(string $from, string $to)` | `differ.DiffToArray(from, to)` |
| `$differ->diffToArray(array $from, array $to)` | `differ.DiffLinesToArray(from, to)` |
| `Differ::OLD`, `ADDED`, `REMOVED` | `diff.Old`, `diff.Added`, `diff.Removed` |
| `Differ::DIFF_LINE_END_WARNING`, `NO_LINE_END_EOF_WARNING` | `diff.DiffLineEndWarning`, `diff.NoLineEndEOFWarning` |
| `(new MyersDiff)->calculate($from, $to)` | `(diff.MyersDiff{}).Calculate(from, to)` |
| `DiffOutputBuilderInterface` | `diff.OutputBuilder` |
| `new StrictUnifiedDiffOutputBuilder($options)` | `diff.NewStrictUnifiedDiffOutputBuilder(opts...)` |
| `new DiffOnlyOutputBuilder($header)` | `diff.NewDiffOnlyOutputBuilder(diff.WithDiffOnlyHeader(header))` |
| `new Parser` / `$parser->parse($diff)` | `diff.NewParser().Parse(input)` |
| `Diff::from()`, `to()`, `chunks()`, `setChunks()` | `Diff.From()`, `To()`, `Chunks()`, `SetChunks()` |
| `Chunk::start()`, `startRange()`, `end()`, `endRange()`, `lines()`, `setLines()` | `Chunk.Start()`, `StartRange()`, `End()`, `EndRange()`, `Lines()`, `SetLines()` |
| `Line::ADDED`, `REMOVED`, `UNCHANGED` | `diff.LineAdded`, `diff.LineRemoved`, `diff.LineUnchanged` |
| `Line::content()`, `type()`, `isAdded()`, `isRemoved()`, `isUnchanged()` | `Line.Content()`, `Type()`, `IsAdded()`, `IsRemoved()`, `IsUnchanged()` |
| `foreach ($diff as $chunk)` / `foreach ($chunk as $line)` | `for _, chunk := range d.All()` / `for _, line := range c.All()` |
| `ConfigurationException` | `*diff.ConfigurationError` matching `diff.ErrConfiguration` |

## Before and after

### Strict unified diff

PHP:

```php
$builder = new StrictUnifiedDiffOutputBuilder([
    'fromFile'     => 'a/app.txt',
    'toFile'       => 'b/app.txt',
    'contextLines' => 1,
]);
$differ = new Differ($builder);
$patch  = $differ->diff("one\ntwo\nthree\n", "one\nchanged\nthree\n");
```

Go:

```go
builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
	diff.WithFromFile("a/app.txt"),
	diff.WithToFile("b/app.txt"),
	diff.WithContextLines(1),
)
if err != nil {
	return err
}
differ := diff.NewDiffer(builder)
patch := differ.Diff("one\ntwo\nthree\n", "one\nchanged\nthree\n")
```

### Parsing a unified diff

PHP:

```php
$diffs = (new Parser)->parse($patch);
foreach ($diffs as $fileDiff) {
    foreach ($fileDiff as $chunk) {
        foreach ($chunk as $line) {
            if ($line->isAdded()) {
                echo $line->content(), "\n";
            }
        }
    }
}
```

Go:

```go
diffs := diff.NewParser().Parse(patch)
for _, fileDiff := range diffs {
	for _, chunk := range fileDiff.All() {
		for _, line := range chunk.All() {
			if line.IsAdded() {
				fmt.Println(line.Content())
			}
		}
	}
}
```

## Deliberate differences

- **Associative PHP array keys (`differ.associative_array_keys`):** PHP's `Differ::getArrayDiffParted()` accepts associative arrays with arbitrary integer or string keys and matches both key and value while trimming the common prefix. Go slices (`[]string`) are positionally indexed, so `Differ.DiffLines` and `Differ.DiffLinesToArray` trim matching prefixes and suffixes by slice index.
- **File names with non-ASCII characters (`parser.file_name_text`):** PHP's `Parser` matches bytes and ends a `---` or `+++` file name at the byte `0x85`. That byte is the NEL character, and it also occurs inside other characters, such as `內` (U+5167). PHP cuts such a name inside the character, so `Diff::from()` and `Diff::to()` return invalid UTF-8. This package reads text: the same header lines match, NEL ends a name, and every other character stays whole, so `Diff.From()` and `Diff.To()` are always valid UTF-8. A name that PHP reduces to lead bytes, as in `--- \u{85}file`, is empty here.
- **Typed options and errors:** `NewStrictUnifiedDiffOutputBuilder` replaces PHP's untyped `array<string, mixed>` options map with typed `StrictUnifiedOption` functional options and returns `*ConfigurationError` (unwrapping to `ErrConfiguration`) instead of throwing `ConfigurationException`.
- **Concurrency safety:** PHP's `StrictUnifiedDiffOutputBuilder` mutates `$this->changed` during `getDiff()`. Go keeps all per-call state on the stack so builders, `Differ`, and `Parser` can be shared safely across goroutines.

## Upgrading from `sebastian/diff` 5–8

This package ports `sebastian/diff` **9.0.1**, which removed two older PHP APIs:

- `UnifiedDiffOutputBuilder` was removed; use `NewStrictUnifiedDiffOutputBuilder` with `WithAddLineNumbers(false)` and `WithEmitDiffLineEndWarning(true)` instead.
- `LongestCommonSubsequenceCalculator` (`TimeEfficientLongestCommonSubsequenceCalculator` and `MemoryEfficientLongestCommonSubsequenceCalculator`) was removed and replaced by `MyersDiff`.
