package diff_test

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	diff "github.com/bowerbird-si/laravel-go-diff"
)

type caseGroup[T any] struct {
	Group string `json:"group"`
	Cases []T    `json:"cases"`
}

type fixtureGroup[T any] struct {
	Group string           `json:"group"`
	Cases []fixtureItem[T] `json:"cases"`
}

type fixtureItem[T any] struct {
	ID  string `json:"id"`
	Out T      `json:"out"`
}

func loadCasesAndFixtures[C any, F any](t *testing.T, group string) ([]C, map[string]F) {
	t.Helper()

	caseBytes, err := os.ReadFile(filepath.Join("testdata", "conformance", "cases", group+".json"))
	if err != nil {
		t.Fatalf("read cases/%s.json: %v", group, err)
	}
	var cg caseGroup[C]
	if err := json.Unmarshal(caseBytes, &cg); err != nil {
		t.Fatalf("unmarshal cases/%s.json: %v", group, err)
	}

	fixBytes, err := os.ReadFile(filepath.Join("testdata", "conformance", "fixtures", group+".json"))
	if err != nil {
		t.Fatalf("read fixtures/%s.json: %v", group, err)
	}
	var fg fixtureGroup[F]
	if err := json.Unmarshal(fixBytes, &fg); err != nil {
		t.Fatalf("unmarshal fixtures/%s.json: %v", group, err)
	}

	out := make(map[string]F, len(fg.Cases))
	for _, item := range fg.Cases {
		out[item.ID] = item.Out
	}
	if len(out) != len(cg.Cases) {
		t.Fatalf("group %s: %d cases vs %d fixtures", group, len(cg.Cases), len(out))
	}
	return cg.Cases, out
}

type rawEntryTuple []json.RawMessage

func decodeEntries(t *testing.T, id string, tuples []rawEntryTuple) []diff.Entry {
	t.Helper()
	entries := make([]diff.Entry, len(tuples))
	for i, tup := range tuples {
		if len(tup) != 2 {
			t.Fatalf("case %s: entry %d has length %d, want 2", id, i, len(tup))
		}
		var line string
		var op int
		if err := json.Unmarshal(tup[0], &line); err != nil {
			t.Fatalf("case %s: entry %d line: %v", id, i, err)
		}
		if err := json.Unmarshal(tup[1], &op); err != nil {
			t.Fatalf("case %s: entry %d op: %v", id, i, err)
		}
		entries[i] = diff.Entry{Line: line, Op: diff.Op(op)}
	}
	return entries
}

func TestConformanceMyers(t *testing.T) {
	type myersCase struct {
		ID   string   `json:"id"`
		Op   string   `json:"op"`
		From []string `json:"from"`
		To   []string `json:"to"`
	}
	type myersFixture struct {
		Entries []rawEntryTuple `json:"entries"`
	}

	cases, fixtures := loadCasesAndFixtures[myersCase, myersFixture](t, "myers")
	var myers diff.MyersDiff

	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			fix, ok := fixtures[tc.ID]
			if !ok {
				t.Fatalf("missing fixture for case %s", tc.ID)
			}
			want := decodeEntries(t, tc.ID, fix.Entries)
			got := myers.Calculate(tc.From, tc.To)
			if !slices.Equal(got, want) {
				t.Fatalf("case %s:\ngot:  %#v\nwant: %#v", tc.ID, got, want)
			}
		})
	}
}

func TestConformanceDiffer(t *testing.T) {
	type differCase struct {
		ID   string          `json:"id"`
		Op   string          `json:"op"`
		From json.RawMessage `json:"from"`
		To   json.RawMessage `json:"to"`
	}
	type differFixture struct {
		Entries []rawEntryTuple `json:"entries"`
	}

	cases, fixtures := loadCasesAndFixtures[differCase, differFixture](t, "differ")
	differ := diff.NewDiffer(diff.NewDiffOnlyOutputBuilder())

	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			fix, ok := fixtures[tc.ID]
			if !ok {
				t.Fatalf("missing fixture for case %s", tc.ID)
			}
			want := decodeEntries(t, tc.ID, fix.Entries)
			got := runDiffToArray(t, differ, tc.ID, tc.From, tc.To)
			if !slices.Equal(got, want) {
				t.Fatalf("case %s:\ngot:  %#v\nwant: %#v", tc.ID, got, want)
			}
		})
	}
}

func TestConformanceDiffOnly(t *testing.T) {
	type diffOnlyCase struct {
		ID     string  `json:"id"`
		Op     string  `json:"op"`
		Header *string `json:"header"`
		From   string  `json:"from"`
		To     string  `json:"to"`
	}
	type diffOnlyFixture struct {
		Diff string `json:"diff"`
	}

	cases, fixtures := loadCasesAndFixtures[diffOnlyCase, diffOnlyFixture](t, "diff_only")

	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			fix, ok := fixtures[tc.ID]
			if !ok {
				t.Fatalf("missing fixture for case %s", tc.ID)
			}
			var opts []diff.DiffOnlyOption
			if tc.Header != nil {
				opts = append(opts, diff.WithDiffOnlyHeader(*tc.Header))
			}
			differ := diff.NewDiffer(diff.NewDiffOnlyOutputBuilder(opts...))
			got := differ.Diff(tc.From, tc.To)
			if got != fix.Diff {
				t.Fatalf("case %s:\ngot:  %q\nwant: %q", tc.ID, got, fix.Diff)
			}
		})
	}
}

type strictOptionsJSON struct {
	AddLineNumbers          *bool   `json:"addLineNumbers"`
	CollapseRanges          *bool   `json:"collapseRanges"`
	CommonLineThreshold     *int    `json:"commonLineThreshold"`
	ContextLines            *int    `json:"contextLines"`
	EmitDiffLineEndWarning  *bool   `json:"emitDiffLineEndWarning"`
	EmitNoLineEndEOFWarning *bool   `json:"emitNoLineEndEofWarning"`
	FromFile                *string `json:"fromFile"`
	FromFileDate            *string `json:"fromFileDate"`
	Header                  *string `json:"header"`
	ToFile                  *string `json:"toFile"`
	ToFileDate              *string `json:"toFileDate"`
}

func (o strictOptionsJSON) toOptions() []diff.StrictUnifiedOption {
	var opts []diff.StrictUnifiedOption
	if o.AddLineNumbers != nil {
		opts = append(opts, diff.WithAddLineNumbers(*o.AddLineNumbers))
	}
	if o.CollapseRanges != nil {
		opts = append(opts, diff.WithCollapseRanges(*o.CollapseRanges))
	}
	if o.CommonLineThreshold != nil {
		opts = append(opts, diff.WithCommonLineThreshold(*o.CommonLineThreshold))
	}
	if o.ContextLines != nil {
		opts = append(opts, diff.WithContextLines(*o.ContextLines))
	}
	if o.EmitDiffLineEndWarning != nil {
		opts = append(opts, diff.WithEmitDiffLineEndWarning(*o.EmitDiffLineEndWarning))
	}
	if o.EmitNoLineEndEOFWarning != nil {
		opts = append(opts, diff.WithEmitNoLineEndEOFWarning(*o.EmitNoLineEndEOFWarning))
	}
	if o.FromFile != nil {
		opts = append(opts, diff.WithFromFile(*o.FromFile))
	}
	if o.FromFileDate != nil {
		opts = append(opts, diff.WithFromFileDate(*o.FromFileDate))
	}
	if o.Header != nil {
		opts = append(opts, diff.WithHeader(*o.Header))
	}
	if o.ToFile != nil {
		opts = append(opts, diff.WithToFile(*o.ToFile))
	}
	if o.ToFileDate != nil {
		opts = append(opts, diff.WithToFileDate(*o.ToFileDate))
	}
	return opts
}

func TestConformanceStrictUnified(t *testing.T) {
	type reuseCall struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	type strictCase struct {
		ID      string            `json:"id"`
		Op      string            `json:"op"`
		From    json.RawMessage   `json:"from"`
		To      json.RawMessage   `json:"to"`
		Options strictOptionsJSON `json:"options"`
		Calls   []reuseCall       `json:"calls"`
	}
	type strictFixture struct {
		Diff    string   `json:"diff"`
		Diffs   []string `json:"diffs"`
		Error   bool     `json:"error"`
		Message string   `json:"message"`
	}

	cases, fixtures := loadCasesAndFixtures[strictCase, strictFixture](t, "strict_unified")

	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			fix, ok := fixtures[tc.ID]
			if !ok {
				t.Fatalf("missing fixture for case %s", tc.ID)
			}

			builder, err := diff.NewStrictUnifiedDiffOutputBuilder(tc.Options.toOptions()...)
			switch tc.Op {
			case "strict_unified_config_error":
				if !fix.Error {
					t.Fatalf("case %s: expected fixture error=true", tc.ID)
				}
				if err == nil {
					t.Fatalf("case %s: expected error %q, got nil", tc.ID, fix.Message)
				}
				if !errors.Is(err, diff.ErrConfiguration) {
					t.Fatalf("case %s: error %v does not match ErrConfiguration", tc.ID, err)
				}
				if err.Error() != fix.Message {
					t.Fatalf("case %s: error = %q, want %q", tc.ID, err.Error(), fix.Message)
				}
			case "strict_unified_empty_entries":
				if err != nil {
					t.Fatalf("case %s: unexpected builder error: %v", tc.ID, err)
				}
				if got := builder.GetDiff(nil); got != fix.Diff {
					t.Fatalf("case %s: got %q, want %q", tc.ID, got, fix.Diff)
				}
			case "strict_unified_reuse":
				if err != nil {
					t.Fatalf("case %s: unexpected builder error: %v", tc.ID, err)
				}
				differ := diff.NewDiffer(builder)
				got := make([]string, len(tc.Calls))
				for i, call := range tc.Calls {
					got[i] = differ.Diff(call.From, call.To)
				}
				if !slices.Equal(got, fix.Diffs) {
					t.Fatalf("case %s:\ngot:  %#v\nwant: %#v", tc.ID, got, fix.Diffs)
				}
			case "strict_unified":
				if err != nil {
					t.Fatalf("case %s: unexpected builder error: %v", tc.ID, err)
				}
				differ := diff.NewDiffer(builder)
				got := runDiff(t, differ, tc.ID, tc.From, tc.To)
				if got != fix.Diff {
					t.Fatalf("case %s:\ngot:  %q\nwant: %q", tc.ID, got, fix.Diff)
				}
			default:
				t.Fatalf("case %s: unsupported op %q", tc.ID, tc.Op)
			}
		})
	}
}

func TestConformanceParser(t *testing.T) {
	type parserCase struct {
		ID    string `json:"id"`
		Op    string `json:"op"`
		Input string `json:"input"`
	}
	type lineJSON struct {
		Type    int    `json:"type"`
		Content string `json:"content"`
	}
	type chunkJSON struct {
		Start      satInt     `json:"start"`
		StartRange satInt     `json:"startRange"`
		End        satInt     `json:"end"`
		EndRange   satInt     `json:"endRange"`
		Lines      []lineJSON `json:"lines"`
	}
	type diffJSON struct {
		From   string      `json:"from"`
		To     string      `json:"to"`
		Chunks []chunkJSON `json:"chunks"`
	}
	type parserFixture struct {
		Diffs []diffJSON `json:"diffs"`
	}

	cases, fixtures := loadCasesAndFixtures[parserCase, parserFixture](t, "parser")
	parser := diff.NewParser()

	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			fix, ok := fixtures[tc.ID]
			if !ok {
				t.Fatalf("missing fixture for case %s", tc.ID)
			}

			got := parser.Parse(tc.Input)
			if len(got) != len(fix.Diffs) {
				t.Fatalf("case %s: got %d diffs, want %d", tc.ID, len(got), len(fix.Diffs))
			}

			for di, wantDiff := range fix.Diffs {
				gotDiff := got[di]
				if gotDiff.From() != wantDiff.From || gotDiff.To() != wantDiff.To {
					t.Fatalf("case %s diff[%d]: headers (%q, %q), want (%q, %q)",
						tc.ID, di, gotDiff.From(), gotDiff.To(), wantDiff.From, wantDiff.To)
				}
				gotChunks := gotDiff.Chunks()
				if len(gotChunks) != len(wantDiff.Chunks) {
					t.Fatalf("case %s diff[%d]: got %d chunks, want %d",
						tc.ID, di, len(gotChunks), len(wantDiff.Chunks))
				}
				for ci, wantChunk := range wantDiff.Chunks {
					gc := gotChunks[ci]
					if satInt(gc.Start()) != wantChunk.Start || satInt(gc.StartRange()) != wantChunk.StartRange ||
						satInt(gc.End()) != wantChunk.End || satInt(gc.EndRange()) != wantChunk.EndRange {
						t.Fatalf("case %s diff[%d] chunk[%d]: bounds (%d,%d,%d,%d), want (%d,%d,%d,%d)",
							tc.ID, di, ci,
							gc.Start(), gc.StartRange(), gc.End(), gc.EndRange(),
							wantChunk.Start, wantChunk.StartRange, wantChunk.End, wantChunk.EndRange)
					}
					gotLines := gc.Lines()
					if len(gotLines) != len(wantChunk.Lines) {
						t.Fatalf("case %s diff[%d] chunk[%d]: got %d lines, want %d",
							tc.ID, di, ci, len(gotLines), len(wantChunk.Lines))
					}
					for li, wantLine := range wantChunk.Lines {
						gl := gotLines[li]
						if int(gl.Type()) != wantLine.Type || gl.Content() != wantLine.Content {
							t.Fatalf("case %s diff[%d] chunk[%d] line[%d]: got (%d, %q), want (%d, %q)",
								tc.ID, di, ci, li, int(gl.Type()), gl.Content(), wantLine.Type, wantLine.Content)
						}
					}
				}
			}
		})
	}
}

// satInt is a JSON number that saturates at the platform's largest int. The fixtures come from
// 64-bit PHP, and a line number above that range reads as the largest int of the platform that
// parses it, in PHP and in this package.
type satInt int

func (s *satInt) UnmarshalJSON(data []byte) error {
	v, err := strconv.ParseUint(strings.Trim(string(data), `"`), 10, 64)
	if err != nil {
		return err
	}

	if v > uint64(math.MaxInt) {
		v = uint64(math.MaxInt)
	}

	*s = satInt(int(v))
	return nil
}

func runDiffToArray(t *testing.T, differ *diff.Differ, id string, fromRaw, toRaw json.RawMessage) []diff.Entry {
	t.Helper()
	var fromStr, toStr string
	if json.Unmarshal(fromRaw, &fromStr) == nil && json.Unmarshal(toRaw, &toStr) == nil {
		return differ.DiffToArray(fromStr, toStr)
	}
	var fromSlice, toSlice []string
	if err := json.Unmarshal(fromRaw, &fromSlice); err != nil {
		t.Fatalf("case %s: unmarshal from: %v", id, err)
	}
	if err := json.Unmarshal(toRaw, &toSlice); err != nil {
		t.Fatalf("case %s: unmarshal to: %v", id, err)
	}
	return differ.DiffLinesToArray(fromSlice, toSlice)
}

func runDiff(t *testing.T, differ *diff.Differ, id string, fromRaw, toRaw json.RawMessage) string {
	t.Helper()
	var fromStr, toStr string
	if json.Unmarshal(fromRaw, &fromStr) == nil && json.Unmarshal(toRaw, &toStr) == nil {
		return differ.Diff(fromStr, toStr)
	}
	var fromSlice, toSlice []string
	if err := json.Unmarshal(fromRaw, &fromSlice); err != nil {
		t.Fatalf("case %s: unmarshal from: %v", id, err)
	}
	if err := json.Unmarshal(toRaw, &toSlice); err != nil {
		t.Fatalf("case %s: unmarshal to: %v", id, err)
	}
	return differ.DiffLines(fromSlice, toSlice)
}
