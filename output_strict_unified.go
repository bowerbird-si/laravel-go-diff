// Ported from sebastian/diff 9.0.1 (src/Output/StrictUnifiedDiffOutputBuilder.php),
// licensed under the BSD-3-Clause License. See NOTICE and LICENSES/BSD-3-Clause.txt.

package diff

import (
	"fmt"
	"strconv"
	"strings"
)

const noLineEndEOFWarningText = "\n\\ No newline at end of file\n"

// StrictUnifiedOption configures a [StrictUnifiedDiffOutputBuilder].
type StrictUnifiedOption func(*strictUnifiedConfig)

type strictUnifiedConfig struct {
	addLineNumbers          bool
	collapseRanges          bool
	commonLineThreshold     int
	contextLines            int
	emitDiffLineEndWarning  bool
	emitNoLineEndEOFWarning bool

	hasFromFile     bool
	fromFile        string
	hasFromFileDate bool
	fromFileDate    string

	hasToFile     bool
	toFile        string
	hasToFileDate bool
	toFileDate    string

	hasHeader bool
	header    string
}

func defaultStrictUnifiedConfig() strictUnifiedConfig {
	return strictUnifiedConfig{
		addLineNumbers:          true,
		collapseRanges:          true,
		commonLineThreshold:     6,
		contextLines:            3,
		emitDiffLineEndWarning:  false,
		emitNoLineEndEOFWarning: true,
	}
}

// WithAddLineNumbers controls whether hunk headers include line ranges
// (`@@ -from,range +to,range @@`, default true) or are rendered without line
// numbers (`@@ @@`, false). Corresponds to the `addLineNumbers` option in PHP.
func WithAddLineNumbers(enabled bool) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.addLineNumbers = enabled
	}
}

// WithCollapseRanges controls whether ranges of length 1 omit the trailing `,1`
// in hunk headers (default true). Corresponds to the `collapseRanges` option in PHP.
func WithCollapseRanges(enabled bool) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.collapseRanges = enabled
	}
}

// WithCommonLineThreshold sets the number of consecutive unchanged lines needed
// before closing the current hunk and starting a new one (default 6, must be > 0).
// Corresponds to the `commonLineThreshold` option in PHP.
func WithCommonLineThreshold(threshold int) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.commonLineThreshold = threshold
	}
}

// WithContextLines sets the number of unchanged context lines included around
// each change (default 3, must be >= 0). Corresponds to the `contextLines` option in PHP.
func WithContextLines(lines int) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.contextLines = lines
	}
}

// WithEmitDiffLineEndWarning controls whether the `#Warning: Strings contain
// different line endings!` entry inserted by [Differ] is rendered (default false).
// Corresponds to the `emitDiffLineEndWarning` option in PHP.
func WithEmitDiffLineEndWarning(enabled bool) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.emitDiffLineEndWarning = enabled
	}
}

// WithEmitNoLineEndEOFWarning controls whether `\ No newline at end of file`
// markers are rendered when the final line lacks a trailing line feed (default true).
// Corresponds to the `emitNoLineEndEofWarning` option in PHP.
func WithEmitNoLineEndEOFWarning(enabled bool) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.emitNoLineEndEOFWarning = enabled
	}
}

// WithFromFile sets the `--- <fromFile>` label in the generated header.
// Required unless [WithHeader] is set. Corresponds to the `fromFile` option in PHP.
func WithFromFile(name string) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.hasFromFile = true
		cfg.fromFile = name
	}
}

// WithFromFileDate appends `\t<date>` to the `--- <fromFile>` header line when
// [WithHeader] is not set. Corresponds to the `fromFileDate` option in PHP.
func WithFromFileDate(date string) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.hasFromFileDate = true
		cfg.fromFileDate = date
	}
}

// WithToFile sets the `+++ <toFile>` label in the generated header.
// Required unless [WithHeader] is set. Corresponds to the `toFile` option in PHP.
func WithToFile(name string) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.hasToFile = true
		cfg.toFile = name
	}
}

// WithToFileDate appends `\t<date>` to the `+++ <toFile>` header line when
// [WithHeader] is not set. Corresponds to the `toFileDate` option in PHP.
func WithToFileDate(date string) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.hasToFileDate = true
		cfg.toFileDate = date
	}
}

// WithHeader sets a verbatim diff header and takes precedence over
// [WithFromFile], [WithToFile], [WithFromFileDate], and [WithToFileDate].
// Passing an empty string omits the header completely. Corresponds to the
// `header` option in PHP.
func WithHeader(header string) StrictUnifiedOption {
	return func(cfg *strictUnifiedConfig) {
		cfg.hasHeader = true
		cfg.header = header
	}
}

// StrictUnifiedDiffOutputBuilder generates strict unified diffs with hunks
// compatible with patch(1) and `git apply`, as well as PHPUnit-style diffs when
// configured with [WithAddLineNumbers](false). Corresponds to
// SebastianBergmann\Diff\Output\StrictUnifiedDiffOutputBuilder in PHP.
//
// It is safe for concurrent use.
type StrictUnifiedDiffOutputBuilder struct {
	addLineNumbers          bool
	collapseRanges          bool
	commonLineThreshold     int
	contextLines            int
	emitDiffLineEndWarning  bool
	emitNoLineEndEOFWarning bool
	header                  string
}

// NewStrictUnifiedDiffOutputBuilder validates opts and returns a
// [StrictUnifiedDiffOutputBuilder]. Returns a [*ConfigurationError] (matching
// [ErrConfiguration]) when required header/file options are missing or numeric
// bounds are violated. Corresponds to
// StrictUnifiedDiffOutputBuilder::__construct in PHP.
func NewStrictUnifiedDiffOutputBuilder(opts ...StrictUnifiedOption) (*StrictUnifiedDiffOutputBuilder, error) {
	cfg := defaultStrictUnifiedConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if cfg.contextLines < 0 {
		return nil, &ConfigurationError{
			Option:   "contextLines",
			Expected: "an int >= 0",
			Got:      "integer#" + strconv.Itoa(cfg.contextLines),
		}
	}

	if cfg.commonLineThreshold <= 0 {
		return nil, &ConfigurationError{
			Option:   "commonLineThreshold",
			Expected: "an int > 0",
			Got:      "integer#" + strconv.Itoa(cfg.commonLineThreshold),
		}
	}

	var header string
	if cfg.hasHeader {
		header = cfg.header
	} else {
		if !cfg.hasFromFile {
			return nil, &ConfigurationError{
				Option:   "fromFile",
				Expected: "a string",
				Got:      "<null>",
			}
		}
		if !cfg.hasToFile {
			return nil, &ConfigurationError{
				Option:   "toFile",
				Expected: "a string",
				Got:      "<null>",
			}
		}

		fromDate := ""
		if cfg.hasFromFileDate {
			fromDate = "\t" + cfg.fromFileDate
		}
		toDate := ""
		if cfg.hasToFileDate {
			toDate = "\t" + cfg.toFileDate
		}
		header = fmt.Sprintf("--- %s%s\n+++ %s%s\n", cfg.fromFile, fromDate, cfg.toFile, toDate)
	}

	return &StrictUnifiedDiffOutputBuilder{
		addLineNumbers:          cfg.addLineNumbers,
		collapseRanges:          cfg.collapseRanges,
		commonLineThreshold:     cfg.commonLineThreshold,
		contextLines:            cfg.contextLines,
		emitDiffLineEndWarning:  cfg.emitDiffLineEndWarning,
		emitNoLineEndEOFWarning: cfg.emitNoLineEndEOFWarning,
		header:                  header,
	}, nil
}

// GetDiff formats entries as a unified diff string with hunks. Returns an empty
// string when entries is empty or contains no changes. Corresponds to
// StrictUnifiedDiffOutputBuilder::getDiff in PHP.
func (b *StrictUnifiedDiffOutputBuilder) GetDiff(entries []Entry) string {
	if b == nil || len(entries) == 0 {
		return ""
	}

	var buf strings.Builder
	if b.header != "" {
		buf.WriteString(b.header)
		if !strings.HasSuffix(b.header, "\n") {
			buf.WriteByte('\n')
		}
	}

	changed := b.writeDiffHunks(&buf, entries)
	if !changed {
		return ""
	}

	out := buf.String()
	if len(out) > 0 {
		last := out[len(out)-1]
		if last != '\n' && last != '\r' {
			return out + "\n"
		}
	}
	return out
}

func (b *StrictUnifiedDiffOutputBuilder) writeDiffHunks(out *strings.Builder, entries []Entry) bool {
	// Work on a copy so we never mutate the caller's slice when inserting EOF warnings.
	work := make([]Entry, len(entries), len(entries)+2)
	copy(work, entries)

	upperLimit := len(work)
	if work[upperLimit-1].Op == Old {
		if !endsWithLF(work[upperLimit-1].Line) {
			work = append(work, Entry{Line: noLineEndEOFWarningText, Op: NoLineEndEOFWarning})
		}
	} else {
		findAdded := true
		findRemoved := true

		for i := upperLimit - 1; i >= 0; i-- {
			op := work[i].Op
			if (op == Added && findAdded) || (op == Removed && findRemoved) {
				if op == Added {
					findAdded = false
				} else {
					findRemoved = false
				}

				if !endsWithLF(work[i].Line) {
					work = insertEntry(work, i+1, Entry{Line: noLineEndEOFWarningText, Op: NoLineEndEOFWarning})
				}

				if !findAdded && !findRemoved {
					break
				}
			}
		}
	}

	cutOff := max(b.commonLineThreshold, b.contextLines)
	hunkCapture := -1
	sameCount := 0
	toRange := 0
	fromRange := 0
	toStart := 1
	fromStart := 1
	changed := false
	lastIdx := -1

	for i, entry := range work {
		lastIdx = i

		if entry.Op == Old {
			if hunkCapture < 0 {
				fromStart++
				toStart++
				continue
			}

			sameCount++
			toRange++
			fromRange++

			if sameCount == cutOff {
				contextStartOffset := b.contextLines
				if hunkCapture-b.contextLines < 0 {
					contextStartOffset = hunkCapture
				}

				b.writeHunk(
					work,
					hunkCapture-contextStartOffset,
					i-cutOff+b.contextLines+1,
					fromStart-contextStartOffset,
					fromRange-cutOff+contextStartOffset+b.contextLines,
					toStart-contextStartOffset,
					toRange-cutOff+contextStartOffset+b.contextLines,
					out,
					&changed,
				)

				fromStart += fromRange
				toStart += toRange

				hunkCapture = -1
				sameCount = 0
				toRange = 0
				fromRange = 0
			}

			continue
		}

		sameCount = 0

		if entry.Op == NoLineEndEOFWarning {
			continue
		}

		changed = true

		if hunkCapture < 0 {
			hunkCapture = i
		}

		if entry.Op == Added {
			toRange++
		}

		if entry.Op == Removed {
			fromRange++
		}
	}

	if hunkCapture < 0 {
		return changed
	}

	contextStartOffset := b.contextLines
	if hunkCapture-b.contextLines < 0 {
		contextStartOffset = hunkCapture
	}

	contextEndOffset := min(sameCount, b.contextLines)

	fromRange -= sameCount
	toRange -= sameCount

	b.writeHunk(
		work,
		hunkCapture-contextStartOffset,
		lastIdx-sameCount+contextEndOffset+1,
		fromStart-contextStartOffset,
		fromRange+contextStartOffset+contextEndOffset,
		toStart-contextStartOffset,
		toRange+contextStartOffset+contextEndOffset,
		out,
		&changed,
	)

	return changed
}

func (b *StrictUnifiedDiffOutputBuilder) writeHunk(
	work []Entry,
	diffStartIndex int,
	diffEndIndex int,
	fromStart int,
	fromRange int,
	toStart int,
	toRange int,
	out *strings.Builder,
	changed *bool,
) {
	if b.addLineNumbers {
		out.WriteString("@@ -")
		out.WriteString(strconv.Itoa(fromStart))
		if !b.collapseRanges || fromRange != 1 {
			out.WriteByte(',')
			out.WriteString(strconv.Itoa(fromRange))
		}
		out.WriteString(" +")
		out.WriteString(strconv.Itoa(toStart))
		if !b.collapseRanges || toRange != 1 {
			out.WriteByte(',')
			out.WriteString(strconv.Itoa(toRange))
		}
		out.WriteString(" @@\n")
	} else {
		out.WriteString("@@ @@\n")
	}

	for i := diffStartIndex; i < diffEndIndex; i++ {
		entry := work[i]
		switch entry.Op {
		case Added:
			*changed = true
			out.WriteByte('+')
			out.WriteString(entry.Line)
		case Removed:
			*changed = true
			out.WriteByte('-')
			out.WriteString(entry.Line)
		case Old:
			out.WriteByte(' ')
			out.WriteString(entry.Line)
		case NoLineEndEOFWarning:
			if b.emitNoLineEndEOFWarning {
				out.WriteString(entry.Line)
			} else {
				out.WriteByte('\n')
			}
		case DiffLineEndWarning:
			if b.emitDiffLineEndWarning {
				out.WriteByte(' ')
				out.WriteString(entry.Line)
			}
		}
	}
}

func endsWithLF(s string) bool {
	return len(s) > 0 && s[len(s)-1] == '\n'
}

func insertEntry(s []Entry, idx int, val Entry) []Entry {
	s = append(s, Entry{})
	copy(s[idx+1:], s[idx:])
	s[idx] = val
	return s
}
