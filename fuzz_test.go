package diff_test

import (
	"slices"
	"testing"

	diff "github.com/bowerbird-si/laravel-go-diff"
)

func FuzzParser(f *testing.F) {
	f.Add("")
	f.Add("--- a/app.txt\n+++ b/app.txt\n@@ -1,2 +1,2 @@\n keep\n-old\n+new\n")
	f.Add("diff --git a/x b/x\nindex 111..222 100644\n--- \"a/file name.txt\"\t2026-01-01\n+++ \"b/file name.txt\"\t2026-01-02\n@@ -1,3 +1,3 @@\n--- a/fake\n+++ b/fake\n keep\n")
	f.Add("--- a\r\n+++ b\r\n@@ -1 +1 @@\r\n-x\r\n+y\r\n")
	f.Add("---  \"\n+++  \"\n@@ -99999999999999999999999999,0 +0,0 @@\n")

	parser := diff.NewParser()
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 64*1024 {
			return
		}
		diffs := parser.Parse(input)
		for _, d := range diffs {
			_ = d.From()
			_ = d.To()
			for _, c := range d.Chunks() {
				if c.StartRange() < 0 || c.EndRange() < 0 {
					t.Fatalf("negative chunk range: %+v", c)
				}
				for _, l := range c.Lines() {
					_ = l.Content()
					_ = l.Type()
				}
			}
		}
	})
}

func FuzzDifferRoundTrip(f *testing.F) {
	f.Add("a\nb\nc\n", "a\nx\nc\n")
	f.Add("foo\r\nbar\r\n", "foo\nbar\n")
	f.Add("", "hello")
	f.Add("hello", "")
	f.Add("A\rB\n", "A\nB\n")

	builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
		diff.WithFromFile("a.txt"),
		diff.WithToFile("b.txt"),
	)
	if err != nil {
		f.Fatalf("builder: %v", err)
	}
	differ := diff.NewDiffer(builder)
	parser := diff.NewParser()

	f.Fuzz(func(t *testing.T, from, to string) {
		if len(from) > 4096 || len(to) > 4096 {
			return
		}

		fromLines := diff.SplitStringByLines(from)
		toLines := diff.SplitStringByLines(to)
		entries := differ.DiffToArray(from, to)

		var rebuiltFrom, rebuiltTo []string
		for _, e := range entries {
			switch e.Op {
			case diff.Old:
				rebuiltFrom = append(rebuiltFrom, e.Line)
				rebuiltTo = append(rebuiltTo, e.Line)
			case diff.Removed:
				rebuiltFrom = append(rebuiltFrom, e.Line)
			case diff.Added:
				rebuiltTo = append(rebuiltTo, e.Line)
			}
		}
		if !slices.Equal(fromLines, rebuiltFrom) {
			t.Fatalf("rebuilt from mismatch: got %q, want %q", rebuiltFrom, fromLines)
		}
		if !slices.Equal(toLines, rebuiltTo) {
			t.Fatalf("rebuilt to mismatch: got %q, want %q", rebuiltTo, toLines)
		}

		unified := differ.Diff(from, to)
		if from == to && unified != "" {
			t.Fatalf("identical inputs produced non-empty strict diff: %q", unified)
		}
		_ = parser.Parse(unified)
	})
}
