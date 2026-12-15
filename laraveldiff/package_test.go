package laraveldiff_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	diff "github.com/bowerbird-si/laravel-go-diff"
	"github.com/bowerbird-si/laravel-go-diff/laraveldiff"
)

func startApp(t *testing.T, options laravel.Options) *laravel.App {
	t.Helper()
	if options.Env == nil {
		options.Env = config.NewEnv(nil)
	}
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}

func TestDefaultRegistration(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		pkg  *laraveldiff.Package
	}{
		{"constructor", laraveldiff.New()},
		{"zero value", &laraveldiff.Package{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			app := startApp(t, laravel.Options{
				Packages: []laravel.Package{tc.pkg},
				Routes: laravel.Routes{
					API: func(route *routing.Router, _ *config.Config) {
						route.Get("/diff", func(r *web.Request) *web.Response {
							out, err := laraveldiff.Diff(r.Context(), "a\nb\n", "a\nc\n")
							if err != nil {
								return web.Fail(err)
							}
							return web.Text(out)
						})
					},
				},
			})

			ctx := app.Context(t.Context())
			wantCfg := laraveldiff.DefaultConfig()
			if got := laraveldiff.ConfigFrom(ctx); !reflect.DeepEqual(got, wantCfg) {
				t.Fatalf("config = %+v, want %+v", got, wantCfg)
			}
			if first, second := laraveldiff.From(ctx), laraveldiff.From(app.Context(t.Context())); first == nil || first != second {
				t.Fatal("expected a shared Service per application")
			}

			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/api/diff", nil))
			wantBody := "--- Original\n+++ New\n@@ -1,2 +1,2 @@\n a\n-b\n+c\n"
			if rec.Code != http.StatusOK || rec.Body.String() != wantBody {
				t.Fatalf("GET /api/diff = (%d, %q), want (200, %q)", rec.Code, rec.Body.String(), wantBody)
			}

			parsed, err := laraveldiff.Parse(ctx, wantBody)
			if err != nil || len(parsed) != 1 || parsed[0].From() != "Original" || parsed[0].To() != "New" {
				t.Fatalf("Parse = (%+v, %v)", parsed, err)
			}

			linesDiff, err := laraveldiff.DiffLines(ctx, []string{"a\n", "b\n"}, []string{"a\n", "c\n"})
			if err != nil || linesDiff != wantBody {
				t.Fatalf("DiffLines = (%q, %v), want %q", linesDiff, err, wantBody)
			}
		})
	}
}

func TestEnvironmentOverrides(t *testing.T) {
	t.Parallel()

	app := startApp(t, laravel.Options{
		Packages: []laravel.Package{laraveldiff.New()},
		Env: config.NewEnv(map[string]string{
			"DIFF_BUILDER":                      "strict_unified",
			"DIFF_FROM_FILE":                    "before.txt",
			"DIFF_FROM_FILE_DATE":               "2026-01-01 00:00:00 +0000",
			"DIFF_TO_FILE":                      "after.txt",
			"DIFF_TO_FILE_DATE":                 "2026-01-02 00:00:00 +0000",
			"DIFF_ADD_LINE_NUMBERS":             "false",
			"DIFF_COLLAPSE_RANGES":              "false",
			"DIFF_COMMON_LINE_THRESHOLD":        "4",
			"DIFF_CONTEXT_LINES":                "1",
			"DIFF_EMIT_DIFF_LINE_END_WARNING":   "true",
			"DIFF_EMIT_NO_LINE_END_EOF_WARNING": "false",
		}),
	})

	ctx := app.Context(t.Context())
	cfg := laraveldiff.ConfigFrom(ctx)
	if cfg.FromFile != "before.txt" || cfg.ToFile != "after.txt" ||
		cfg.FromFileDate == nil || *cfg.FromFileDate != "2026-01-01 00:00:00 +0000" ||
		cfg.ToFileDate == nil || *cfg.ToFileDate != "2026-01-02 00:00:00 +0000" ||
		cfg.AddLineNumbers || cfg.CollapseRanges ||
		cfg.CommonLineThreshold != 4 || cfg.ContextLines != 1 ||
		!cfg.EmitDiffLineEndWarning || cfg.EmitNoLineEndEOFWarning {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	out, err := laraveldiff.Diff(ctx, "x\r\n", "x\n")
	if err != nil {
		t.Fatal(err)
	}
	want := "--- before.txt\t2026-01-01 00:00:00 +0000\n+++ after.txt\t2026-01-02 00:00:00 +0000\n@@ @@\n #Warning: Strings contain different line endings!\n-x\r\n+x\n"
	if out != want {
		t.Fatalf("Diff = %q, want %q", out, want)
	}
}

func TestDiffOnlyAndHeaderOverride(t *testing.T) {
	t.Parallel()

	app := startApp(t, laravel.Options{
		Packages: []laravel.Package{laraveldiff.New(func(cfg *laraveldiff.Config) {
			cfg.Builder = laraveldiff.BuilderDiffOnly
			cfg.Header = new("")
		})},
	})

	ctx := app.Context(t.Context())
	out, err := laraveldiff.Diff(ctx, "keep\nold\n", "keep\nnew\n")
	if err != nil {
		t.Fatal(err)
	}
	if out != "-old\n+new\n" {
		t.Fatalf("Diff = %q, want %q", out, "-old\n+new\n")
	}
}

func TestMalformedEnvironmentFailsStartup(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ key, value string }{
		{"DIFF_BUILDER", "unknown"},
		{"DIFF_COMMON_LINE_THRESHOLD", "0"},
		{"DIFF_COMMON_LINE_THRESHOLD", "-3"},
		{"DIFF_CONTEXT_LINES", "-1"},
		{"DIFF_ADD_LINE_NUMBERS", "maybe"},
	} {
		t.Run(tc.key+"/"+tc.value, func(t *testing.T) {
			t.Parallel()
			app, err := laravel.New(laravel.Options{
				Packages: []laravel.Package{laraveldiff.New()},
				Env:      config.NewEnv(map[string]string{tc.key: tc.value}),
			})
			if app != nil || err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("startup = (%v, %v), want error mentioning %s", app, err, tc.key)
			}
		})
	}
}

func TestInvalidConfigFailsStartup(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		configure func(*laraveldiff.Config)
	}{
		{"unknown builder", func(c *laraveldiff.Config) { c.Builder = "bogus" }},
		{"negative context", func(c *laraveldiff.Config) { c.ContextLines = -1 }},
		{"zero threshold", func(c *laraveldiff.Config) { c.CommonLineThreshold = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			app, err := laravel.New(laravel.Options{
				Packages: []laravel.Package{laraveldiff.New(tc.configure)},
				Env:      config.NewEnv(nil),
			})
			if app != nil || !errors.Is(err, diff.ErrConfiguration) {
				t.Fatalf("startup = (%v, %v), want ErrConfiguration", app, err)
			}
		})
	}
}

func TestNilReceiversAndIsolation(t *testing.T) {
	t.Parallel()

	var pkg *laraveldiff.Package
	if err := pkg.Register(nil); err == nil {
		t.Fatal("expected error for nil package")
	}
	if err := laraveldiff.New().Register(nil); err == nil {
		t.Fatal("expected error for nil registrar")
	}
	if err := laraveldiff.New().Register(&laravel.Registrar{}); err == nil {
		t.Fatal("expected error for nil registrar env")
	}

	var svc *laraveldiff.Service
	if got := svc.Config(); !reflect.DeepEqual(got, laraveldiff.Config{}) {
		t.Fatalf("nil service Config = %+v", got)
	}
	if svc.OutputBuilder() != nil || svc.Differ() != nil || svc.Parser() != nil {
		t.Fatal("nil service accessors should return nil")
	}
	if _, err := svc.Diff("a", "b"); err == nil {
		t.Fatal("expected error from nil service Diff")
	}
	if _, err := svc.DiffLines(nil, nil); err == nil {
		t.Fatal("expected error from nil service DiffLines")
	}
	if _, err := svc.DiffToArray("a", "b"); err == nil {
		t.Fatal("expected error from nil service DiffToArray")
	}
	if _, err := svc.DiffLinesToArray(nil, nil); err == nil {
		t.Fatal("expected error from nil service DiffLinesToArray")
	}
	if _, err := svc.Parse(""); err == nil {
		t.Fatal("expected error from nil service Parse")
	}

	header := "H1\n"
	cfg := laraveldiff.DefaultConfig()
	cfg.Header = &header
	s, err := cfg.Service()
	if err != nil {
		t.Fatal(err)
	}
	header = "MUTATED\n"
	if got := *s.Config().Header; got != "H1\n" {
		t.Fatalf("mutating original pointer mutated service config: %q", got)
	}
	entries, err := s.DiffToArray("a\n", "b\n")
	if err != nil || len(entries) != 2 {
		t.Fatalf("DiffToArray = (%+v, %v)", entries, err)
	}
	entries2, err := s.DiffLinesToArray([]string{"a\n"}, []string{"b\n"})
	if err != nil || len(entries2) != 2 {
		t.Fatalf("DiffLinesToArray = (%+v, %v)", entries2, err)
	}
	if s.OutputBuilder() == nil || s.Differ() == nil || s.Parser() == nil {
		t.Fatal("expected non-nil OutputBuilder, Differ, and Parser")
	}
}
