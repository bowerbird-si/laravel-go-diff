# Getting started

Install laravel-go-diff, render your first unified diff with the framework-free core package, and register the Laravel for Go service.

## Prerequisites

- Go 1.27 or newer.
- Optional: `go.laravel.com` v0.3.0 if you use the `laraveldiff` adapter package.

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-diff
```

## Minimal example (core package)

Import `github.com/bowerbird-si/laravel-go-diff` to compute line diffs with zero third-party dependencies:

```go
package main

import (
	"fmt"

	diff "github.com/bowerbird-si/laravel-go-diff"
)

func main() {
	builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
		diff.WithFromFile("Original"),
		diff.WithToFile("New"),
	)
	if err != nil {
		panic(err)
	}

	differ := diff.NewDiffer(builder)
	fmt.Print(differ.Diff("foo\nbar\n", "foo\nbaz\n"))
}
```

Output:

```diff
--- Original
+++ New
@@ -1,2 +1,2 @@
 foo
-bar
+baz
```

## Register in Laravel for Go

Register `laraveldiff.New()` in `laravel.Options.Packages` to install a shared, concurrency-safe `*laraveldiff.Service`:

```go
app, err := laravel.New(laravel.Options{
	Env: config.NewEnv(nil),
	Packages: []laravel.Package{
		laraveldiff.New(func(cfg *laraveldiff.Config) {
			cfg.FromFile = "before.txt"
			cfg.ToFile = "after.txt"
		}),
	},
})
if err != nil {
	return err
}
defer func() { _ = app.Close() }()

ctx := app.Context(context.Background())
patch, err := laraveldiff.Diff(ctx, "alpha\nbeta\n", "alpha\ngamma\n")
```

Environment variables with the `DIFF_` prefix (such as `DIFF_BUILDER`, `DIFF_FROM_FILE`, `DIFF_TO_FILE`, `DIFF_CONTEXT_LINES`, and `DIFF_COMMON_LINE_THRESHOLD`) are loaded first, then callbacks run in order. Invalid values stop application startup with an error matching `diff.ErrConfiguration`.

## Next

- Configure hunk headers, context lines, warnings, and custom renderers in [Output builders](output-builders.md).
- Parse existing patches into structured types in [Parsing diffs](parsing.md).
- Explore complete application patterns in the [Cookbook](cookbook.md).
- Compare PHP and Go APIs in [Migrating from PHP](migrating-from-php.md).
