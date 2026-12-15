# Cookbook

Complete, tested recipes for generating unified diffs in Laravel routes, formatting PHPUnit-style diffs, summarizing incoming patches, and building custom output renderers.

Every recipe below is compiled and verified in [`laraveldiff/cookbook_test.go`](../laraveldiff/cookbook_test.go).

## 1. Serve a strict unified diff from a Laravel API route

**Goal:** Compare two stored text revisions in a Laravel for Go handler and return a `patch`-compatible unified diff with timestamps.

**Setup:** Register `laraveldiff.New()` in `laravel.Options.Packages`.

```go
app, err := laravel.New(laravel.Options{
	Env: config.NewEnv(nil),
	Packages: []laravel.Package{
		laraveldiff.New(func(cfg *laraveldiff.Config) {
			cfg.FromFile = "a/policy.txt"
			cfg.FromFileDate = new("2026-01-15 10:00:00 +0000")
			cfg.ToFile = "b/policy.txt"
			cfg.ToFileDate = new("2026-01-16 12:30:00 +0000")
		}),
	},
	Routes: laravel.Routes{
		API: func(route *routing.Router, _ *config.Config) {
			route.Get("/revisions/diff", func(r *web.Request) *web.Response {
				patch, err := laraveldiff.Diff(
					r.Context(),
					"max_retries = 3\ntimeout = 30s\n",
					"max_retries = 5\ntimeout = 30s\n",
				)
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(patch)
			})
		},
	},
})
```

**How it works and pitfalls:** `laraveldiff.Diff` reads the shared `*laraveldiff.Service` from the request context and never mutates builder state across requests. When both inputs are identical, `StrictUnifiedDiffOutputBuilder` returns `""`; check for an empty response if your API should return `204 No Content`.

## 2. Produce PHPUnit-style diffs with line-ending warnings

**Goal:** Render human-readable diffs with `@@ @@` hunk headers and `#Warning: Strings contain different line endings!` when comparing strings with CRLF vs LF endings.

**Setup:** Import `github.com/bowerbird-si/laravel-go-diff`.

```go
builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
	diff.WithFromFile("Expected"),
	diff.WithToFile("Actual"),
	diff.WithAddLineNumbers(false),
	diff.WithEmitDiffLineEndWarning(true),
)
if err != nil {
	return "", err
}

differ := diff.NewDiffer(builder)
out := differ.Diff("line1\r\nline2\r\n", "line1\nline2\n")
```

**How it works and pitfalls:** `StrictUnifiedDiffOutputBuilder` suppresses line-ending warnings by default because `#Warning:` lines are not valid input for `patch(1)` or `git apply`. Enable `WithEmitDiffLineEndWarning(true)` only for human-readable test or audit output.

## 3. Parse a multi-file unified patch and count changes per file

**Goal:** Inspect a unified diff submitted by a webhook or CI job and compute added and removed line counts for each file without invoking external `git` binaries.

**Setup:** Import `github.com/bowerbird-si/laravel-go-diff`.

```go
type FileSummary struct {
	From    string
	To      string
	Added   int
	Removed int
}

func SummarizePatch(patch string) []FileSummary {
	parsed := diff.NewParser().Parse(patch)
	summaries := make([]FileSummary, 0, len(parsed))

	for _, fileDiff := range parsed {
		s := FileSummary{From: fileDiff.From(), To: fileDiff.To()}
		for _, chunk := range fileDiff.All() {
			for _, line := range chunk.All() {
				switch {
				case line.IsAdded():
					s.Added++
				case line.IsRemoved():
					s.Removed++
				}
			}
		}
		summaries = append(summaries, s)
	}
	return summaries
}
```

**How it works and pitfalls:** `Parser.Parse` tracks each hunk's declared line counts, so removed or added lines that start with `---` or `+++` (such as SQL comments) stay inside the hunk and are counted accurately.

## 4. Write a custom `OutputBuilder`

**Goal:** Emit a compact one-line change summary (`+added -removed ~unchanged`) directly from `Differ.Diff` without building full unified hunks.

**Setup:** Implement `diff.OutputBuilder`.

```go
type StatsOutputBuilder struct{}

func (StatsOutputBuilder) GetDiff(entries []diff.Entry) string {
	var added, removed, unchanged int
	for _, entry := range entries {
		switch entry.Op {
		case diff.Added:
			added++
		case diff.Removed:
			removed++
		case diff.Old:
			unchanged++
		}
	}
	return fmt.Sprintf("+%d -%d ~%d", added, removed, unchanged)
}

differ := diff.NewDiffer(StatsOutputBuilder{})
summary := differ.Diff("a\nb\nc\n", "a\nx\ny\nc\n")
// "+2 -1 ~2"
```

**How it works and pitfalls:** `Differ.DiffToArray` may prepend a `diff.DiffLineEndWarning` entry when line endings differ. Ignore or explicitly handle non-content ops (`DiffLineEndWarning`, `NoLineEndEOFWarning`) in custom builders so they are not miscounted as content lines.
