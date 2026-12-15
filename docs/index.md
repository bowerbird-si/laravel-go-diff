# laravel-go-diff

Go port of [`sebastian/diff`](https://github.com/sebastianbergmann/diff) 9.0.1: Myers line diff engine, unified diff output builders, and unified diff parser.

Use the standard-library-only root `diff` package without a framework, or install `laraveldiff` to register a concurrency-safe diff service configured from `DIFF_*` environment variables in a Laravel for Go application.

## Start

| If you want to… | Read |
| --- | --- |
| Install the module, diff two strings, and register `laraveldiff.New()` | [Getting started](getting-started.md) |

## Guides

| If you want to… | Read |
| --- | --- |
| Configure `StrictUnifiedDiffOutputBuilder`, `DiffOnlyOutputBuilder`, or custom builders | [Output builders](output-builders.md) |
| Parse unified diffs into `Diff`, `Chunk`, and `Line` values | [Parsing diffs](parsing.md) |
| Copy tested recipes for Laravel routes, PHPUnit-style diffs, patch summaries, and custom builders | [Cookbook](cookbook.md) |

## Migration and troubleshooting

| If you want to… | Read |
| --- | --- |
| Map PHP `sebastian/diff` 9.0.1 calls and options to Go and review differences | [Migrating from PHP](migrating-from-php.md) |
| Diagnose configuration errors, empty diffs, EOF markers, and line-ending warnings | [Troubleshooting](troubleshooting.md) |

Community package, not affiliated with Laravel.
