package diff_test

import (
	"slices"
	"testing"

	diff "github.com/bowerbird-si/laravel-go-diff"
)

func TestModelTypes(t *testing.T) {
	t.Run("Line", func(t *testing.T) {
		added := diff.NewLine(diff.LineAdded, "content")
		if added.Type() != diff.LineAdded || !added.IsAdded() || added.IsRemoved() || added.IsUnchanged() {
			t.Errorf("added line predicates failed: %+v", added)
		}
		if added.Content() != "content" {
			t.Errorf("Content() = %q, want %q", added.Content(), "content")
		}

		removed := diff.NewLine(diff.LineRemoved, "old")
		if removed.Type() != diff.LineRemoved || !removed.IsRemoved() || removed.IsAdded() || removed.IsUnchanged() {
			t.Errorf("removed line predicates failed: %+v", removed)
		}

		unchanged := diff.DefaultLine()
		if unchanged.Type() != diff.LineUnchanged || !unchanged.IsUnchanged() || unchanged.Content() != "" {
			t.Errorf("DefaultLine() = %+v", unchanged)
		}

		if diff.LineAdded.String() != "added" || diff.LineRemoved.String() != "removed" ||
			diff.LineUnchanged.String() != "unchanged" || diff.LineType(99).String() != "unknown" {
			t.Errorf("unexpected LineType.String values")
		}
	})

	t.Run("Chunk", func(t *testing.T) {
		def := diff.DefaultChunk()
		if def.Start() != 0 || def.StartRange() != 1 || def.End() != 0 || def.EndRange() != 1 || len(def.Lines()) != 0 {
			t.Fatalf("DefaultChunk() = %+v", def)
		}

		lines := []diff.Line{diff.NewLine(diff.LineAdded, "a")}
		chunk := diff.NewChunk(1, 2, 3, 4, lines)
		lines[0] = diff.NewLine(diff.LineRemoved, "mutated")
		if chunk.Start() != 1 || chunk.StartRange() != 2 || chunk.End() != 3 || chunk.EndRange() != 4 {
			t.Fatalf("unexpected chunk bounds: %+v", chunk)
		}
		if got := chunk.Lines(); len(got) != 1 || got[0].Content() != "a" || !got[0].IsAdded() {
			t.Fatalf("defensive clone failed: %+v", got)
		}

		replacement := []diff.Line{
			diff.NewLine(diff.LineAdded, "added"),
			diff.NewLine(diff.LineRemoved, "removed"),
		}
		chunk.SetLines(replacement)
		if !slices.Equal(chunk.Lines(), replacement) {
			t.Fatalf("SetLines failed: got %+v, want %+v", chunk.Lines(), replacement)
		}

		var seen []diff.Line
		for idx, l := range chunk.All() {
			if idx != len(seen) {
				t.Fatalf("unexpected iterator index %d", idx)
			}
			seen = append(seen, l)
		}
		if !slices.Equal(seen, replacement) {
			t.Fatalf("All() yielded %+v, want %+v", seen, replacement)
		}
	})

	t.Run("Diff", func(t *testing.T) {
		d := diff.NewDiff("a/file.txt", "b/file.txt", nil)
		if d.From() != "a/file.txt" || d.To() != "b/file.txt" || len(d.Chunks()) != 0 {
			t.Fatalf("unexpected Diff: %+v", d)
		}

		chunks := []diff.Chunk{diff.DefaultChunk(), diff.NewChunk(2, 3, 2, 4, nil)}
		d.SetChunks(chunks)
		if len(d.Chunks()) != 2 || d.Chunks()[1].Start() != 2 || d.Chunks()[1].StartRange() != 3 {
			t.Fatalf("SetChunks failed: %+v", d.Chunks())
		}

		count := 0
		for idx, c := range d.All() {
			if idx != count {
				t.Fatalf("unexpected index %d", idx)
			}
			_ = c
			count++
		}
		if count != 2 {
			t.Fatalf("All() count = %d, want 2", count)
		}
	})
}

func TestParser(t *testing.T) {
	parser := diff.NewParser()

	t.Run("empty input", func(t *testing.T) {
		if got := parser.Parse(""); len(got) != 0 {
			t.Fatalf("got %+v, want empty", got)
		}
	})

	t.Run("spaces in filenames", func(t *testing.T) {
		patch := "diff --git a/Foo Bar.txt b/Foo Bar.txt\n" +
			"index abcdefg..abcdefh 100644\n" +
			"--- a/Foo Bar.txt\n" +
			"+++ b/Foo Bar.txt\n" +
			"@@ -20,4 +20,5 @@ class Foo\n" +
			"     const ONE = 1;\n" +
			"     const TWO = 2;\n" +
			"+    const THREE = 3;\n" +
			"     const FOUR = 4;\n"

		diffs := parser.Parse(patch)
		if len(diffs) != 1 {
			t.Fatalf("got %d diffs, want 1", len(diffs))
		}
		if diffs[0].From() != "a/Foo Bar.txt" || diffs[0].To() != "b/Foo Bar.txt" {
			t.Fatalf("got %q -> %q", diffs[0].From(), diffs[0].To())
		}
		if len(diffs[0].Chunks()) != 1 || len(diffs[0].Chunks()[0].Lines()) != 4 {
			t.Fatalf("unexpected chunks: %+v", diffs[0].Chunks())
		}
	})

	t.Run("spaces in filenames with timestamp and quotes", func(t *testing.T) {
		patch := "diff --git a/Foo Bar.txt b/Foo Bar.txt\n" +
			"index abcdefg..abcdefh 100644\n" +
			"--- \"a/Foo Bar.txt\"  2020-10-02 13:31:52.938811371 +0200\n" +
			"+++ \"b/Foo Bar.txt\"  2020-10-02 13:31:50.022792064 +0200\n" +
			"@@ -20,4 +20,5 @@ class Foo\n" +
			"     const ONE = 1;\n" +
			"     const TWO = 2;\n" +
			"+    const THREE = 3;\n" +
			"     const FOUR = 4;"

		diffs := parser.Parse(patch)
		if len(diffs) != 1 || diffs[0].From() != "a/Foo Bar.txt" || diffs[0].To() != "b/Foo Bar.txt" {
			t.Fatalf("got %+v", diffs)
		}
	})

	t.Run("multiple files", func(t *testing.T) {
		patch := "diff --git a/Test.txt b/Test.txt\n" +
			"index abcdefg..abcdefh 100644\n" +
			"--- a/Test.txt\n" +
			"+++ b/Test.txt\n" +
			"@@ -1,3 +1,2 @@\n" +
			" A\n" +
			"-B\n" +
			"\n" +
			"diff --git a/Test123.txt b/Test123.txt\n" +
			"index abcdefg..abcdefh 100644\n" +
			"--- a/Test2.txt\n" +
			"+++ b/Test2.txt\n" +
			"@@ -1,2 +1,3 @@\n" +
			" A\n" +
			"+B"

		diffs := parser.Parse(patch)
		if len(diffs) != 2 {
			t.Fatalf("got %d diffs, want 2", len(diffs))
		}
		if diffs[0].From() != "a/Test.txt" || diffs[0].To() != "b/Test.txt" {
			t.Fatalf("diff[0] = %q -> %q", diffs[0].From(), diffs[0].To())
		}
		if diffs[1].From() != "a/Test2.txt" || diffs[1].To() != "b/Test2.txt" {
			t.Fatalf("diff[1] = %q -> %q", diffs[1].From(), diffs[1].To())
		}
	})

	t.Run("does not mistake content lines for header lines (9.0.1)", func(t *testing.T) {
		patch := "diff --git a/migration.sql b/migration.sql\n" +
			"index abcdefg..abcdefh 100644\n" +
			"--- a/migration.sql\n" +
			"+++ b/migration.sql\n" +
			"@@ -1,5 +1,6 @@\n" +
			" -- header comment\n" +
			"+-- a comment added by this change\n" +
			"+-- b comment added by this change\n" +
			"-++ a stray marker removed\n" +
			"--- a/foo gone\n" +
			"+++ b/foo added\n" +
			"--- x removed\n" +
			"+++ y added\n" +
			" SELECT 1;"

		diffs := parser.Parse(patch)
		if len(diffs) != 1 {
			t.Fatalf("got %d diffs, want 1", len(diffs))
		}
		lines := diffs[0].Chunks()[0].Lines()
		want := []diff.Line{
			diff.NewLine(diff.LineUnchanged, "-- header comment"),
			diff.NewLine(diff.LineAdded, "-- a comment added by this change"),
			diff.NewLine(diff.LineAdded, "-- b comment added by this change"),
			diff.NewLine(diff.LineRemoved, "++ a stray marker removed"),
			diff.NewLine(diff.LineRemoved, "-- a/foo gone"),
			diff.NewLine(diff.LineAdded, "++ b/foo added"),
			diff.NewLine(diff.LineRemoved, "-- x removed"),
			diff.NewLine(diff.LineAdded, "++ y added"),
			diff.NewLine(diff.LineUnchanged, "SELECT 1;"),
		}
		if !slices.Equal(lines, want) {
			t.Fatalf("got:\n%+v\nwant:\n%+v", lines, want)
		}
	})

	t.Run("continues with next file after short chunk", func(t *testing.T) {
		patch := "diff --git a/first.txt b/first.txt\n" +
			"index abcdefg..abcdefh 100644\n" +
			"--- a/first.txt\n" +
			"+++ b/first.txt\n" +
			"@@ -1,3 +1,3 @@\n" +
			" shared\n" +
			"-removed\n" +
			"+added\n" +
			"diff --git a/second.txt b/second.txt\n" +
			"index abcdefg..abcdefh 100644\n" +
			"--- a/second.txt\n" +
			"+++ b/second.txt\n" +
			"@@ -1 +1 @@\n" +
			"-old\n" +
			"+new"

		diffs := parser.Parse(patch)
		if len(diffs) != 2 {
			t.Fatalf("got %d diffs, want 2", len(diffs))
		}
		if len(diffs[0].Chunks()[0].Lines()) != 3 || len(diffs[1].Chunks()[0].Lines()) != 2 {
			t.Fatalf("unexpected line counts: %d, %d", len(diffs[0].Chunks()[0].Lines()), len(diffs[1].Chunks()[0].Lines()))
		}
	})

	t.Run("zero and omitted ranges", func(t *testing.T) {
		patch := "diff --git a/Test.txt b/Test.txt\n" +
			"index abcdefg..abcdefh 100644\n" +
			"--- a/Test.txt\n" +
			"+++ b/Test.txt\n" +
			"@@ -49,0 +49,0 @@\n" +
			"@@ -50 +50 @@\n" +
			" A\n" +
			"-B"

		diffs := parser.Parse(patch)
		if len(diffs) != 1 || len(diffs[0].Chunks()) != 2 {
			t.Fatalf("got %+v", diffs)
		}
		c0, c1 := diffs[0].Chunks()[0], diffs[0].Chunks()[1]
		if c0.Start() != 49 || c0.StartRange() != 0 || c0.End() != 49 || c0.EndRange() != 0 {
			t.Fatalf("c0 = %+v", c0)
		}
		if c1.Start() != 50 || c1.StartRange() != 1 || c1.End() != 50 || c1.EndRange() != 1 {
			t.Fatalf("c1 = %+v", c1)
		}
	})

	t.Run("round trip strict unified output", func(t *testing.T) {
		builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
			diff.WithFromFile("a/app.go"),
			diff.WithToFile("b/app.go"),
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		out := diff.NewDiffer(builder).Diff("line1\nline2\nline3\n", "line1\nchanged\nline3\n")
		parsed := parser.Parse(out)
		if len(parsed) != 1 {
			t.Fatalf("got %d diffs, want 1", len(parsed))
		}
		if parsed[0].From() != "a/app.go" || parsed[0].To() != "b/app.go" {
			t.Fatalf("unexpected headers: %q -> %q", parsed[0].From(), parsed[0].To())
		}
		chunks := parsed[0].Chunks()
		if len(chunks) != 1 || chunks[0].Start() != 1 || chunks[0].StartRange() != 3 || chunks[0].End() != 1 || chunks[0].EndRange() != 3 {
			t.Fatalf("unexpected chunks: %+v", chunks)
		}
		wantLines := []diff.Line{
			diff.NewLine(diff.LineUnchanged, "line1"),
			diff.NewLine(diff.LineRemoved, "line2"),
			diff.NewLine(diff.LineAdded, "changed"),
			diff.NewLine(diff.LineUnchanged, "line3"),
		}
		if !slices.Equal(chunks[0].Lines(), wantLines) {
			t.Fatalf("got lines %+v, want %+v", chunks[0].Lines(), wantLines)
		}
	})
}

func TestParserFileNamesAreText(t *testing.T) {
	parser := diff.NewParser()

	// The NEL character ends a file name, as it does in PHP.
	diffs := parser.Parse("--- a\u0085b\t2026-01-01\n+++ b\n@@ -1 +1 @@\n")
	if len(diffs) != 1 || diffs[0].From() != "a" || diffs[0].To() != "b" {
		t.Fatalf("NEL should end the file name: %+v", diffs)
	}

	// PHP matches this header too, with the one-byte name 0xc2; here the name is empty.
	diffs = parser.Parse("--- \u0085b\n+++ b\n@@ -1 +1 @@\n")
	if len(diffs) != 1 || diffs[0].From() != "" || diffs[0].To() != "b" {
		t.Fatalf("a name PHP reduces to lead bytes should be empty: %+v", diffs)
	}

	// PHP matches bytes and cuts these names inside the character (its From() holds "a/" and
	// the first byte of 內). The port reads text and keeps them.
	diffs = parser.Parse("--- a/內容.txt\n+++ b/內容.txt\n@@ -1 +1 @@\n")
	if len(diffs) != 1 || diffs[0].From() != "a/內容.txt" || diffs[0].To() != "b/內容.txt" {
		t.Fatalf("non-ASCII file names should stay whole: %+v", diffs)
	}
}
