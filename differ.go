// Ported from sebastian/diff 9.0.1 (src/Differ.php and src/Output/DiffOutputBuilderInterface.php),
// licensed under the BSD-3-Clause License. See NOTICE and LICENSES/BSD-3-Clause.txt.

package diff

import "strings"

const diffLineEndWarningText = "#Warning: Strings contain different line endings!\n"

// OutputBuilder converts a diff script produced by [Differ] into a textual diff
// representation. Corresponds to SebastianBergmann\Diff\Output\DiffOutputBuilderInterface in PHP.
type OutputBuilder interface {
	// GetDiff formats the given diff entries into a string.
	// Corresponds to DiffOutputBuilderInterface::getDiff in PHP.
	GetDiff(entries []Entry) string
}

// Differ computes line-by-line differences between two strings or slices of
// lines and renders them through an [OutputBuilder]. Corresponds to
// SebastianBergmann\Diff\Differ in PHP.
//
// A Differ is safe for concurrent use as long as its configured [OutputBuilder]
// is safe for concurrent use (both built-in builders are concurrency-safe).
type Differ struct {
	outputBuilder OutputBuilder
}

// NewDiffer creates a [Differ] backed by outputBuilder. Corresponds to
// Differ::__construct in PHP.
func NewDiffer(outputBuilder OutputBuilder) *Differ {
	return &Differ{outputBuilder: outputBuilder}
}

// Diff computes the diff between two strings and renders it using the
// configured [OutputBuilder]. Returns an empty string if d or its output
// builder is nil. Corresponds to Differ::diff(string, string) in PHP.
func (d *Differ) Diff(from, to string) string {
	if d == nil || d.outputBuilder == nil {
		return ""
	}
	return d.outputBuilder.GetDiff(d.DiffToArray(from, to))
}

// DiffLines computes the diff between two slices of lines or tokens and renders
// it using the configured [OutputBuilder]. Returns an empty string if d or its
// output builder is nil. Corresponds to Differ::diff(array, array) in PHP.
func (d *Differ) DiffLines(from, to []string) string {
	if d == nil || d.outputBuilder == nil {
		return ""
	}
	return d.outputBuilder.GetDiff(d.DiffLinesToArray(from, to))
}

// DiffToArray splits from and to into lines and returns the normalized diff
// script, prepending a [DiffLineEndWarning] entry when the inputs use different
// line endings. Corresponds to Differ::diffToArray(string, string) in PHP.
func (d *Differ) DiffToArray(from, to string) []Entry {
	return d.DiffLinesToArray(SplitStringByLines(from), SplitStringByLines(to))
}

// DiffLinesToArray computes the normalized diff script between two slices of
// lines or tokens, prepending a [DiffLineEndWarning] entry when the inputs use
// different line endings. Corresponds to Differ::diffToArray(array, array) in PHP.
func (d *Differ) DiffLinesToArray(from, to []string) []Entry {
	fromMid, toMid, start, end := partSliceDiff(from, to)

	middle := (MyersDiff{}).Calculate(fromMid, toMid)
	entries := make([]Entry, 0, len(start)+len(middle)+len(end)+1)

	for _, token := range start {
		entries = append(entries, Entry{Line: token, Op: Old})
	}
	entries = append(entries, middle...)
	for _, token := range end {
		entries = append(entries, Entry{Line: token, Op: Old})
	}

	if detectUnmatchedLineEndings(entries) {
		withWarning := make([]Entry, len(entries)+1)
		withWarning[0] = Entry{Line: diffLineEndWarningText, Op: DiffLineEndWarning}
		copy(withWarning[1:], entries)
		return withWarning
	}

	return entries
}

// SplitStringByLines splits input into lines while preserving each line's
// trailing line feed, matching PHP 8.4 PCRE2's preg_split('/(.*\R)/', $input,
// -1, PREG_SPLIT_DELIM_CAPTURE | PREG_SPLIT_NO_EMPTY) used by
// Differ::splitStringByLines.
//
// In PCRE2's default LF newline mode, .* is auto-possessified before \R, so
// lines split strictly after each '\n' byte (preserving '\r\n' intact and
// leaving embedded bare '\r' characters inside a line).
func SplitStringByLines(input string) []string {
	if input == "" {
		return []string{}
	}

	lines := make([]string, 0, strings.Count(input, "\n")+1)
	start := 0
	for start < len(input) {
		idx := strings.IndexByte(input[start:], '\n')
		if idx < 0 {
			lines = append(lines, input[start:])
			break
		}
		end := start + idx + 1
		lines = append(lines, input[start:end])
		start = end
	}
	return lines
}

func partSliceDiff(from, to []string) (fromMid, toMid, start, end []string) {
	prefixLen := 0
	minLen := min(len(from), len(to))
	for prefixLen < minLen && from[prefixLen] == to[prefixLen] {
		prefixLen++
	}

	start = from[:prefixLen]
	fromRem := from[prefixLen:]
	toRem := to[prefixLen:]

	suffixLen := 0
	remMin := min(len(fromRem), len(toRem))
	for suffixLen < remMin && fromRem[len(fromRem)-1-suffixLen] == toRem[len(toRem)-1-suffixLen] {
		suffixLen++
	}

	end = fromRem[len(fromRem)-suffixLen:]
	fromMid = fromRem[:len(fromRem)-suffixLen]
	toMid = toRem[:len(toRem)-suffixLen]
	return fromMid, toMid, start, end
}

func detectUnmatchedLineEndings(entries []Entry) bool {
	// Bitmask of observed line breaks:
	// bit 0: "" (always present, matching PHP's ['' => true])
	// bit 1: "\n"
	// bit 2: "\r\n"
	// bit 3: "\r"
	const (
		lbNone uint8 = 1 << iota
		lbLF
		lbCRLF
		lbCR
	)

	oldBreaks := lbNone
	newBreaks := lbNone

	for _, entry := range entries {
		switch entry.Op {
		case Old:
			lb := classifyLinebreak(entry.Line)
			oldBreaks |= lb
			newBreaks |= lb
		case Added:
			newBreaks |= classifyLinebreak(entry.Line)
		case Removed:
			oldBreaks |= classifyLinebreak(entry.Line)
		}
	}

	// If either input or output has no line breaks at all, raise no warning.
	if newBreaks == lbNone || oldBreaks == lbNone {
		return false
	}

	return newBreaks != oldBreaks
}

func classifyLinebreak(line string) uint8 {
	const (
		lbNone uint8 = 1 << iota
		lbLF
		lbCRLF
		lbCR
	)

	n := len(line)
	if n == 0 {
		return lbNone
	}
	last := line[n-1]
	if last == '\r' {
		return lbCR
	}
	if last != '\n' {
		return lbNone
	}
	if n >= 2 && line[n-2] == '\r' {
		return lbCRLF
	}
	return lbLF
}
