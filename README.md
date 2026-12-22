# laravel-go-diff

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-diff/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-diff/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-diff) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-diff/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20101%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND BSD-3-Clause](https://img.shields.io/badge/licence-MIT%20AND%20BSD--3--Clause-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`sebastian/diff`](https://github.com/sebastianbergmann/diff): Myers line diff engine, configurable unified diff output builders, and structured unified diff parser.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** alpha.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-diff
```

```go
package diff_test

import (
	"fmt"

	diff "github.com/bowerbird-si/laravel-go-diff"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
		diff.WithFromFile("Original"),
		diff.WithToFile("New"),
	)
	if err != nil {
		panic(err)
	}

	differ := diff.NewDiffer(builder)
	fmt.Print(differ.Diff("foo\nbar\n", "foo\nbaz\n"))
	// Output:
	// --- Original
	// +++ New
	// @@ -1,2 +1,2 @@
	//  foo
	// -bar
	// +baz
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [sebastian/diff](https://github.com/sebastianbergmann/diff) 9.0.1 (commit `a2df6626c1ba`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 28 | 26 | 2 | 0 | 101 | 2026-12-19 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-diff/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Associative PHP array keys (`differ.associative_array_keys`):** PHP's `Differ::diffToArray()` accepts hybrid `array<int|string, int|string>` inputs and compares both array keys and values during prefix trimming. Go slices (`[]string`) are positionally indexed, so `Differ.DiffLines` and `Differ.DiffLinesToArray` trim matching prefixes and suffixes by slice position.
- **File names with non-ASCII characters (`parser.file_name_text`):** PHP's `Parser` matches bytes and ends a `---` or `+++` file name at the byte `0x85`. That byte is the NEL character, and it also occurs inside other characters, such as `內` (U+5167). PHP cuts such a name inside the character, so `Diff::from()` and `Diff::to()` return invalid UTF-8. This package reads text: the same header lines match, NEL ends a name, and every other character stays whole, so `Diff.From()` and `Diff.To()` are always valid UTF-8.
- **Typed Go configuration options:** `NewStrictUnifiedDiffOutputBuilder` uses functional options (`WithFromFile`, `WithContextLines`, etc.) instead of an untyped PHP array, and returns a `*ConfigurationError` matching `ErrConfiguration` instead of throwing `ConfigurationException`.
- **Concurrency safety:** `Differ`, `StrictUnifiedDiffOutputBuilder`, `DiffOnlyOutputBuilder`, and `Parser` keep no mutable per-call state and are safe for concurrent use.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-diff/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-diff` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
31 tests · 101 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-diff`](https://github.com/bowerbird-si/laravel-rust-diff): the Rust version of this package.
- [`laravel-go-htmldiff`](https://github.com/bowerbird-si/laravel-go-htmldiff): visual HTML diff generator.
- [`laravel-go-json-diff`](https://github.com/bowerbird-si/laravel-go-json-diff): JSON diff, RFC 6902 patch, and RFC 7396 merge patch.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [sebastian/diff](https://github.com/sebastianbergmann/diff). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: `MIT AND BSD-3-Clause`. The [MIT licence](LICENSE) covers the code. See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for bundled data.
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
