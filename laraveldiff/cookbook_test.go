package laraveldiff_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	diff "github.com/bowerbird-si/laravel-go-diff"
	"github.com/bowerbird-si/laravel-go-diff/laraveldiff"
)

func TestCookbookLaravelRouteWithTimestamps(t *testing.T) {
	t.Parallel()

	app := startApp(t, laravel.Options{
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

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/api/revisions/diff", nil))
	want := "--- a/policy.txt\t2026-01-15 10:00:00 +0000\n" +
		"+++ b/policy.txt\t2026-01-16 12:30:00 +0000\n" +
		"@@ -1,2 +1,2 @@\n" +
		"-max_retries = 3\n" +
		"+max_retries = 5\n" +
		" timeout = 30s\n"
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Fatalf("GET /api/revisions/diff = (%d, %q), want (200, %q)", rec.Code, rec.Body.String(), want)
	}
}

func TestCookbookPHPUnitStyleDiff(t *testing.T) {
	t.Parallel()

	builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
		diff.WithFromFile("Expected"),
		diff.WithToFile("Actual"),
		diff.WithAddLineNumbers(false),
		diff.WithEmitDiffLineEndWarning(true),
	)
	if err != nil {
		t.Fatal(err)
	}

	differ := diff.NewDiffer(builder)
	got := differ.Diff("line1\r\nline2\r\n", "line1\nline2\n")
	want := "--- Expected\n+++ Actual\n@@ @@\n #Warning: Strings contain different line endings!\n-line1\r\n-line2\r\n+line1\n+line2\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

type fileSummary struct {
	From    string
	To      string
	Added   int
	Removed int
}

func summarizePatch(patch string) []fileSummary {
	parsed := diff.NewParser().Parse(patch)
	summaries := make([]fileSummary, 0, len(parsed))
	for _, fileDiff := range parsed {
		s := fileSummary{From: fileDiff.From(), To: fileDiff.To()}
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

func TestCookbookSummarizePatch(t *testing.T) {
	t.Parallel()

	patch := "diff --git a/migration.sql b/migration.sql\n" +
		"index 1111111..2222222 100644\n" +
		"--- a/migration.sql\n" +
		"+++ b/migration.sql\n" +
		"@@ -1,3 +1,4 @@\n" +
		" -- comment\n" +
		"--- old header comment\n" +
		"+++ new header comment\n" +
		"+SELECT 2;\n" +
		" SELECT 1;\n"

	got := summarizePatch(patch)
	want := []fileSummary{{
		From:    "a/migration.sql",
		To:      "b/migration.sql",
		Added:   2,
		Removed: 1,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

type statsOutputBuilder struct{}

func (statsOutputBuilder) GetDiff(entries []diff.Entry) string {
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

func TestCookbookCustomOutputBuilder(t *testing.T) {
	t.Parallel()

	differ := diff.NewDiffer(statsOutputBuilder{})
	if got, want := differ.Diff("a\nb\nc\n", "a\nx\ny\nc\n"), "+2 -1 ~2"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
