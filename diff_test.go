package diff_test

import (
	"errors"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	diff "github.com/bowerbird-si/laravel-go-diff"
)

func TestVersionNonEmpty(t *testing.T) {
	if diff.Version == "" {
		t.Fatal("Version must not be empty")
	}
}

func TestOpString(t *testing.T) {
	cases := []struct {
		op   diff.Op
		want string
	}{
		{diff.Old, "old"},
		{diff.Added, "added"},
		{diff.Removed, "removed"},
		{diff.DiffLineEndWarning, "diff_line_end_warning"},
		{diff.NoLineEndEOFWarning, "no_line_end_eof_warning"},
		{diff.Op(99), "unknown"},
	}
	for _, tc := range cases {
		if got := tc.op.String(); got != tc.want {
			t.Errorf("Op(%d).String() = %q, want %q", tc.op, got, tc.want)
		}
	}
}

func TestMyersDiff(t *testing.T) {
	var myers diff.MyersDiff

	t.Run("both empty", func(t *testing.T) {
		got := myers.Calculate(nil, nil)
		if len(got) != 0 {
			t.Fatalf("got %v, want empty", got)
		}
	})

	t.Run("from empty", func(t *testing.T) {
		got := myers.Calculate(nil, []string{"a", "b"})
		want := []diff.Entry{
			{Line: "a", Op: diff.Added},
			{Line: "b", Op: diff.Added},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("to empty", func(t *testing.T) {
		got := myers.Calculate([]string{"a", "b"}, nil)
		want := []diff.Entry{
			{Line: "a", Op: diff.Removed},
			{Line: "b", Op: diff.Removed},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("identical sequences", func(t *testing.T) {
		for _, size := range []int{1, 2, 3, 100, 1000} {
			seq := make([]string, size)
			want := make([]diff.Entry, size)
			for i := range size {
				s := strconv.Itoa(i + 1)
				seq[i] = s
				want[i] = diff.Entry{Line: s, Op: diff.Old}
			}
			got := myers.Calculate(seq, seq)
			if !slices.Equal(got, want) {
				t.Fatalf("size %d: mismatch", size)
			}
		}
	})

	t.Run("completely distinct", func(t *testing.T) {
		got := myers.Calculate([]string{"A", "B", "C"}, []string{"D", "E", "F"})
		want := []diff.Entry{
			{Line: "A", Op: diff.Removed},
			{Line: "B", Op: diff.Removed},
			{Line: "C", Op: diff.Removed},
			{Line: "D", Op: diff.Added},
			{Line: "E", Op: diff.Added},
			{Line: "F", Op: diff.Added},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("single substitution in middle", func(t *testing.T) {
		got := myers.Calculate([]string{"a", "b", "c"}, []string{"a", "d", "c"})
		want := []diff.Entry{
			{Line: "a", Op: diff.Old},
			{Line: "b", Op: diff.Removed},
			{Line: "d", Op: diff.Added},
			{Line: "c", Op: diff.Old},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("strict string comparison", func(t *testing.T) {
		got := myers.Calculate([]string{"5"}, []string{"05"})
		want := []diff.Entry{
			{Line: "5", Op: diff.Removed},
			{Line: "05", Op: diff.Added},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("edit script round trip", func(t *testing.T) {
		rng := rand.New(rand.NewSource(42))
		alphabet := []string{"a", "b", "c", "d", "e"}
		for trial := range 200 {
			n := rng.Intn(41)
			m := rng.Intn(41)
			from := make([]string, n)
			to := make([]string, m)
			for i := range n {
				from[i] = alphabet[rng.Intn(len(alphabet))]
			}
			for i := range m {
				to[i] = alphabet[rng.Intn(len(alphabet))]
			}

			script := myers.Calculate(from, to)
			rebuiltFrom := make([]string, 0, n)
			rebuiltTo := make([]string, 0, m)
			for _, e := range script {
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

			if !slices.Equal(from, rebuiltFrom) {
				t.Fatalf("trial %d: rebuilt from %v != %v", trial, rebuiltFrom, from)
			}
			if !slices.Equal(to, rebuiltTo) {
				t.Fatalf("trial %d: rebuilt to %v != %v", trial, rebuiltTo, to)
			}
		}
	})

	t.Run("reversed sequence optimal edit distance", func(t *testing.T) {
		from := []string{"1", "2", "3", "4", "5", "6", "7", "8"}
		to := slices.Clone(from)
		slices.Reverse(to)

		script := myers.Calculate(from, to)
		var removes, adds, olds int
		for _, e := range script {
			switch e.Op {
			case diff.Removed:
				removes++
			case diff.Added:
				adds++
			case diff.Old:
				olds++
			}
		}
		if removes != 7 || adds != 7 || olds != 1 {
			t.Fatalf("got removes=%d adds=%d olds=%d, want 7/7/1", removes, adds, olds)
		}
	})
}

func TestSplitStringByLines(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{"", []string{}},
		{"a", []string{"a"}},
		{"a\n", []string{"a\n"}},
		{"a\r", []string{"a\r"}},
		{"a\r\n", []string{"a\r\n"}},
		{"\n", []string{"\n"}},
		{"\r", []string{"\r"}},
		{"\r\n", []string{"\r\n"}},
		{"A\nB\n\nC\n", []string{"A\n", "B\n", "\n", "C\n"}},
		{"A\r\nB\n\nC\r", []string{"A\r\n", "B\n", "\n", "C\r"}},
		{"\nA\r\nB\n\nC", []string{"\n", "A\r\n", "B\n", "\n", "C"}},
		// PCRE2 auto-possessification: bare \r does not split.
		{"A\rB\n", []string{"A\rB\n"}},
		{"A\rB", []string{"A\rB"}},
		{"A\rB\rC", []string{"A\rB\rC"}},
	}

	for _, tc := range cases {
		got := diff.SplitStringByLines(tc.input)
		if !slices.Equal(got, tc.want) {
			t.Errorf("SplitStringByLines(%q) = %#v, want %#v", tc.input, got, tc.want)
		}
	}
}

func TestDifferDiffToArrayAndText(t *testing.T) {
	builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
		diff.WithFromFile("Original"),
		diff.WithToFile("New"),
		diff.WithAddLineNumbers(false),
		diff.WithEmitDiffLineEndWarning(true),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	differ := diff.NewDiffer(builder)

	t.Run("string diffToArray", func(t *testing.T) {
		cases := []struct {
			from string
			to   string
			want []diff.Entry
		}{
			{"a", "b", []diff.Entry{{"a", diff.Removed}, {"b", diff.Added}}},
			{"ba", "bc", []diff.Entry{{"ba", diff.Removed}, {"bc", diff.Added}}},
			{"ab", "cb", []diff.Entry{{"ab", diff.Removed}, {"cb", diff.Added}}},
			{"abc", "adc", []diff.Entry{{"abc", diff.Removed}, {"adc", diff.Added}}},
			{"ab", "abc", []diff.Entry{{"ab", diff.Removed}, {"abc", diff.Added}}},
			{"bc", "abc", []diff.Entry{{"bc", diff.Removed}, {"abc", diff.Added}}},
			{"abc", "abbc", []diff.Entry{{"abc", diff.Removed}, {"abbc", diff.Added}}},
			{"abcdde", "abcde", []diff.Entry{{"abcdde", diff.Removed}, {"abcde", diff.Added}}},
			{
				"<?php\r\n",
				"<?php\n",
				[]diff.Entry{
					{"#Warning: Strings contain different line endings!\n", diff.DiffLineEndWarning},
					{"<?php\r\n", diff.Removed},
					{"<?php\n", diff.Added},
				},
			},
		}

		for _, tc := range cases {
			got := differ.DiffToArray(tc.from, tc.to)
			if !slices.Equal(got, tc.want) {
				t.Errorf("DiffToArray(%q, %q) = %#v, want %#v", tc.from, tc.to, got, tc.want)
			}
		}
	})

	t.Run("slice diffToArray", func(t *testing.T) {
		got := differ.DiffLinesToArray([]string{"<?php\r\n"}, []string{"<?php\n"})
		want := []diff.Entry{
			{"#Warning: Strings contain different line endings!\n", diff.DiffLineEndWarning},
			{"<?php\r\n", diff.Removed},
			{"<?php\n", diff.Added},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}

		gotDiff := differ.DiffLines([]string{"one"}, []string{"two"})
		wantDiff := "--- Original\n+++ New\n@@ @@\n-one\n\\ No newline at end of file\n+two\n\\ No newline at end of file\n"
		if gotDiff != wantDiff {
			t.Fatalf("DiffLines = %q, want %q", gotDiff, wantDiff)
		}
	})

	t.Run("text rendering", func(t *testing.T) {
		cases := []struct {
			from string
			to   string
			want string
		}{
			{
				"a",
				"b",
				"--- Original\n+++ New\n@@ @@\n-a\n\\ No newline at end of file\n+b\n\\ No newline at end of file\n",
			},
			{
				"A\nB",
				"A1\nB",
				"--- Original\n+++ New\n@@ @@\n-A\n+A1\n B\n\\ No newline at end of file\n",
			},
			{
				"a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\n",
				"a\np\nc\nd\ne\nf\ng\nh\ni\nw\nk\n",
				"--- Original\n+++ New\n@@ @@\n a\n-b\n+p\n c\n d\n e\n@@ @@\n g\n h\n i\n-j\n+w\n k\n",
			},
			{
				"A\n1\n2\n3\n4\n5\n6\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n",
				"B\n1\n2\n3\n4\n5\n6\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n",
				"--- Original\n+++ New\n@@ @@\n-A\n+B\n 1\n 2\n 3\n",
			},
			{
				"<?php\r\nA\n",
				"<?php\nA\n",
				"--- Original\n+++ New\n@@ @@\n #Warning: Strings contain different line endings!\n-<?php\r\n+<?php\n A\n",
			},
			{
				"a\r\n",
				"\nc\r",
				"--- Original\n+++ New\n@@ @@\n #Warning: Strings contain different line endings!\n-a\r\n+\n+c\r\n\\ No newline at end of file\n",
			},
		}

		for i, tc := range cases {
			got := differ.Diff(tc.from, tc.to)
			if got != tc.want {
				t.Errorf("case %d: got %q, want %q", i, got, tc.want)
			}
		}
	})

	t.Run("nil receiver and nil builder", func(t *testing.T) {
		var nilDiffer *diff.Differ
		if got := nilDiffer.Diff("a", "b"); got != "" {
			t.Errorf("nil differ.Diff = %q, want empty", got)
		}
		if got := nilDiffer.DiffLines([]string{"a"}, []string{"b"}); got != "" {
			t.Errorf("nil differ.DiffLines = %q, want empty", got)
		}

		emptyDiffer := diff.NewDiffer(nil)
		if got := emptyDiffer.Diff("a", "b"); got != "" {
			t.Errorf("nil builder Diff = %q, want empty", got)
		}
		if got := emptyDiffer.DiffLines([]string{"a"}, []string{"b"}); got != "" {
			t.Errorf("nil builder DiffLines = %q, want empty", got)
		}
	})
}

func TestDiffOnlyOutputBuilder(t *testing.T) {
	t.Run("default header", func(t *testing.T) {
		differ := diff.NewDiffer(diff.NewDiffOnlyOutputBuilder())
		got := differ.Diff("a\n", "b\n")
		want := "--- Original\n+++ New\n-a\n+b\n"
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	cases := []struct {
		name   string
		header string
		from   string
		to     string
		want   string
	}{
		{"line ending warning", "", "A\r\n", "B\n", " #Warning: Strings contain different line endings!\n-A\r\n+B\n"},
		{"leading newline", "", "\nA", "\nB", "-A\n+B\n"},
		{"identical empty header", "", "a", "a", ""},
		{"middle blank lines", "", "A\n\n\nB", "C\n\n\nB", "-A\n+C\n"},
		{"identical header no nl", "header", "a", "a", "header\n"},
		{"identical header with nl", "header\n", "a", "a", "header\n"},
		{"cr line ending preserved", "", "A\r", "B\r", "-A\r+B\r"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			differ := diff.NewDiffer(diff.NewDiffOnlyOutputBuilder(diff.WithDiffOnlyHeader(tc.header)))
			got := differ.Diff(tc.from, tc.to)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStrictUnifiedDiffOutputBuilder(t *testing.T) {
	mustDiffer := func(t *testing.T, opts ...diff.StrictUnifiedOption) *diff.Differ {
		t.Helper()
		b, err := diff.NewStrictUnifiedDiffOutputBuilder(opts...)
		if err != nil {
			t.Fatalf("NewStrictUnifiedDiffOutputBuilder: %v", err)
		}
		return diff.NewDiffer(b)
	}

	t.Run("basic diff generation", func(t *testing.T) {
		differ := mustDiffer(t, diff.WithFromFile("input.txt"), diff.WithToFile("output.txt"))
		cases := []struct {
			from string
			to   string
			want string
		}{
			{"A\nB\n", "A\rB\n", "--- input.txt\n+++ output.txt\n@@ -1,2 +1 @@\n-A\n-B\n+A\rB\n"},
			{"\n", "\r", "--- input.txt\n+++ output.txt\n@@ -1 +1 @@\n-\n+\r\n\\ No newline at end of file\n"},
			{"\r", "\n", "--- input.txt\n+++ output.txt\n@@ -1 +1 @@\n-\r\n\\ No newline at end of file\n+\n"},
			{"X\nA\nA\n", "X\nA\nB\n", "--- input.txt\n+++ output.txt\n@@ -1,3 +1,3 @@\n X\n A\n-A\n+B\n"},
			{"X\nA\nA", "X\nA\nB\n", "--- input.txt\n+++ output.txt\n@@ -1,3 +1,3 @@\n X\n A\n-A\n\\ No newline at end of file\n+B\n"},
			{"A\nA\nA\n", "A\nA\nB", "--- input.txt\n+++ output.txt\n@@ -1,3 +1,3 @@\n A\n A\n-A\n+B\n\\ No newline at end of file\n"},
			{"A", "B", "--- input.txt\n+++ output.txt\n@@ -1 +1 @@\n-A\n\\ No newline at end of file\n+B\n\\ No newline at end of file\n"},
			{"1\n2", "1\n2", ""},
			{"1\n", "1\n", ""},
			{"", "\nA\n", "--- input.txt\n+++ output.txt\n@@ -1,0 +1,2 @@\n+\n+A\n"},
			{"\nA\n", "", "--- input.txt\n+++ output.txt\n@@ -1,2 +1,0 @@\n-\n-A\n"},
		}
		for i, tc := range cases {
			got := differ.Diff(tc.from, tc.to)
			if got != tc.want {
				t.Errorf("case %d: got %q, want %q", i, got, tc.want)
			}
		}
	})

	t.Run("dates and collapseRanges false", func(t *testing.T) {
		differ := mustDiffer(t,
			diff.WithFromFile("before.txt"),
			diff.WithFromFileDate("2026-01-02 17:38:11.586413675 +0100"),
			diff.WithToFile("after.txt"),
			diff.WithToFileDate("2026-01-03 12:09:43.086719482 +0100"),
			diff.WithCollapseRanges(false),
		)
		got := differ.Diff("B\n", "X\n")
		want := "--- before.txt\t2026-01-02 17:38:11.586413675 +0100\n+++ after.txt\t2026-01-03 12:09:43.086719482 +0100\n@@ -1,1 +1,1 @@\n-B\n+X\n"
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("custom header options", func(t *testing.T) {
		d1 := mustDiffer(t, diff.WithHeader("--- Expected\n+++ Actual\n"))
		if got, want := d1.Diff("a\n", "b\n"), "--- Expected\n+++ Actual\n@@ -1 +1 @@\n-a\n+b\n"; got != want {
			t.Errorf("custom header: got %q, want %q", got, want)
		}

		d2 := mustDiffer(t, diff.WithHeader("CUSTOM\n"), diff.WithFromFile("ignored.txt"), diff.WithToFile("ignored.txt"))
		if got, want := d2.Diff("a\n", "b\n"), "CUSTOM\n@@ -1 +1 @@\n-a\n+b\n"; got != want {
			t.Errorf("header precedence: got %q, want %q", got, want)
		}

		d3 := mustDiffer(t, diff.WithHeader("NO TRAILING NEWLINE"))
		if got, want := d3.Diff("a\n", "b\n"), "NO TRAILING NEWLINE\n@@ -1 +1 @@\n-a\n+b\n"; got != want {
			t.Errorf("header without nl: got %q, want %q", got, want)
		}

		d4 := mustDiffer(t, diff.WithHeader(""))
		if got, want := d4.Diff("a\n", "b\n"), "@@ -1 +1 @@\n-a\n+b\n"; got != want {
			t.Errorf("empty header: got %q, want %q", got, want)
		}
	})

	t.Run("line numbers and warnings", func(t *testing.T) {
		dNoNums := mustDiffer(t, diff.WithAddLineNumbers(false), diff.WithFromFile("input.txt"), diff.WithToFile("output.txt"))
		if got, want := dNoNums.Diff("a\n", "b\n"), "--- input.txt\n+++ output.txt\n@@ @@\n-a\n+b\n"; got != want {
			t.Errorf("addLineNumbers=false: got %q, want %q", got, want)
		}

		dNoEOF := mustDiffer(t, diff.WithEmitNoLineEndEOFWarning(false), diff.WithFromFile("input.txt"), diff.WithToFile("output.txt"))
		if got, want := dNoEOF.Diff("a", "b"), "--- input.txt\n+++ output.txt\n@@ -1 +1 @@\n-a\n+b\n"; got != want {
			t.Errorf("emitNoLineEndEOFWarning=false: got %q, want %q", got, want)
		}

		dWarn := mustDiffer(t, diff.WithAddLineNumbers(false), diff.WithEmitDiffLineEndWarning(true), diff.WithFromFile("input.txt"), diff.WithToFile("output.txt"))
		if got, want := dWarn.Diff("foo\r\n", "foo\n"), "--- input.txt\n+++ output.txt\n@@ @@\n #Warning: Strings contain different line endings!\n-foo\r\n+foo\n"; got != want {
			t.Errorf("emitDiffLineEndWarning=true: got %q, want %q", got, want)
		}

		dDefault := mustDiffer(t, diff.WithFromFile("input.txt"), diff.WithToFile("output.txt"))
		if got, want := dDefault.Diff("foo\r\n", "foo\n"), "--- input.txt\n+++ output.txt\n@@ -1 +1 @@\n-foo\r\n+foo\n"; got != want {
			t.Errorf("emitDiffLineEndWarning=false: got %q, want %q", got, want)
		}
	})

	t.Run("context lines and commonLineThreshold", func(t *testing.T) {
		from := "A\nB\nC\nD\nE\nF\nX\nG\nH\nI\nJ\nK\nL\nM\n"
		to := "A\nB\nC\nD\nE\nF\nY\nG\nH\nI\nJ\nK\nL\nM\n"

		cases := []struct {
			name      string
			from      string
			to        string
			ctx       int
			threshold int
			want      string
		}{
			{
				"M no linebreak EOF .1",
				from,
				strings.TrimSuffix(to, "\n"),
				7,
				6,
				"--- input.txt\n+++ output.txt\n@@ -1,14 +1,14 @@\n A\n B\n C\n D\n E\n F\n-X\n+Y\n G\n H\n I\n J\n K\n L\n-M\n+M\n\\ No newline at end of file\n",
			},
			{
				"M no linebreak EOF .2",
				strings.TrimSuffix(from, "\n"),
				to,
				7,
				6,
				"--- input.txt\n+++ output.txt\n@@ -1,14 +1,14 @@\n A\n B\n C\n D\n E\n F\n-X\n+Y\n G\n H\n I\n J\n K\n L\n-M\n\\ No newline at end of file\n+M\n",
			},
			{
				"M no linebreak EOF .3",
				strings.TrimSuffix(from, "\n"),
				strings.TrimSuffix(to, "\n"),
				7,
				6,
				"--- input.txt\n+++ output.txt\n@@ -1,14 +1,14 @@\n A\n B\n C\n D\n E\n F\n-X\n+Y\n G\n H\n I\n J\n K\n L\n M\n",
			},
			{
				"M no linebreak EOF .4",
				strings.TrimSuffix(from, "\n"),
				strings.TrimSuffix(to, "\n"),
				10000,
				10000,
				"--- input.txt\n+++ output.txt\n@@ -1,14 +1,14 @@\n A\n B\n C\n D\n E\n F\n-X\n+Y\n G\n H\n I\n J\n K\n L\n M\n\\ No newline at end of file\n",
			},
			{
				"threshold 2 context 1",
				"1\nX\n3\nY\n5\n6\n7\n8\nX\n0\n",
				"1\n2\n3\n4\n5\n6\n7\n8\n9\n0\n",
				1,
				2,
				"--- input.txt\n+++ output.txt\n@@ -1,5 +1,5 @@\n 1\n-X\n+2\n 3\n-Y\n+4\n 5\n@@ -8,3 +8,3 @@\n 8\n-X\n+9\n 0\n",
			},
			{
				"threshold 1 context 0",
				"1\nX\n3\nY\n5\n6\n7\n8\nX\n0\n",
				"1\n2\n3\n4\n5\n6\n7\n8\n9\n0\n",
				0,
				1,
				"--- input.txt\n+++ output.txt\n@@ -2 +2 @@\n-X\n+2\n@@ -4 +4 @@\n-Y\n+4\n@@ -9 +9 @@\n-X\n+9\n",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				d := mustDiffer(t,
					diff.WithFromFile("input.txt"),
					diff.WithToFile("output.txt"),
					diff.WithContextLines(tc.ctx),
					diff.WithCommonLineThreshold(tc.threshold),
				)
				if got := d.Diff(tc.from, tc.to); got != tc.want {
					t.Errorf("got:\n%q\nwant:\n%q", got, tc.want)
				}
			})
		}
	})

	t.Run("invalid configuration", func(t *testing.T) {
		cases := []struct {
			name string
			opts []diff.StrictUnifiedOption
			want string
		}{
			{"missing fromFile", nil, `Option "fromFile" must be a string, got "<null>".`},
			{"missing toFile", []diff.StrictUnifiedOption{diff.WithFromFile("a.txt")}, `Option "toFile" must be a string, got "<null>".`},
			{"negative contextLines", []diff.StrictUnifiedOption{diff.WithHeader(""), diff.WithContextLines(-1)}, `Option "contextLines" must be an int >= 0, got "integer#-1".`},
			{"zero commonLineThreshold", []diff.StrictUnifiedOption{diff.WithHeader(""), diff.WithCommonLineThreshold(0)}, `Option "commonLineThreshold" must be an int > 0, got "integer#0".`},
			{"negative commonLineThreshold", []diff.StrictUnifiedOption{diff.WithHeader(""), diff.WithCommonLineThreshold(-2)}, `Option "commonLineThreshold" must be an int > 0, got "integer#-2".`},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := diff.NewStrictUnifiedDiffOutputBuilder(tc.opts...)
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !errors.Is(err, diff.ErrConfiguration) {
					t.Errorf("errors.Is(%v, ErrConfiguration) = false", err)
				}
				if err.Error() != tc.want {
					t.Errorf("Error() = %q, want %q", err.Error(), tc.want)
				}
			})
		}
	})

	t.Run("reuse and concurrent calls", func(t *testing.T) {
		differ := mustDiffer(t, diff.WithFromFile("input.txt"), diff.WithToFile("output.txt"))
		var wg sync.WaitGroup
		for range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 50 {
					if got := differ.Diff("A\nB\n", "A\nX\n"); got != "--- input.txt\n+++ output.txt\n@@ -1,2 +1,2 @@\n A\n-B\n+X\n" {
						t.Errorf("unexpected diff: %q", got)
					}
					if got := differ.Diff("A\n", "A\n"); got != "" {
						t.Errorf("expected empty diff for identical input, got %q", got)
					}
				}
			}()
		}
		wg.Wait()
	})
}

type summaryOutputBuilder struct{}

func (summaryOutputBuilder) GetDiff(entries []diff.Entry) string {
	var added, removed int
	for _, e := range entries {
		switch e.Op {
		case diff.Added:
			added++
		case diff.Removed:
			removed++
		}
	}
	return "+" + strconv.Itoa(added) + " -" + strconv.Itoa(removed)
}

func TestCustomOutputBuilder(t *testing.T) {
	differ := diff.NewDiffer(summaryOutputBuilder{})
	if got, want := differ.Diff("a\nb\n", "a\nc\nd\n"), "+2 -1"; got != want {
		t.Fatalf("custom builder output = %q, want %q", got, want)
	}
}
