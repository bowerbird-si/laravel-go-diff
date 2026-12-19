// Ported from sebastian/diff 9.0.1 (src/Parser.php),
// licensed under the BSD-3-Clause License. See NOTICE and LICENSES/BSD-3-Clause.txt.

package diff

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Parser parses unified diff text (such as output from `git diff`, `diff -u`,
// or [StrictUnifiedDiffOutputBuilder]) into structured [Diff], [Chunk], and
// [Line] values. Corresponds to SebastianBergmann\Diff\Parser in PHP.
//
// The zero value is ready to use and safe for concurrent calls.
type Parser struct{}

// NewParser returns a new [Parser]. Corresponds to `new Parser()` in PHP.
func NewParser() *Parser {
	return &Parser{}
}

// Parse parses unified diff text into a slice of [Diff] values, one per file
// section. Corresponds to Parser::parse in PHP.
func (p *Parser) Parse(input string) []Diff {
	lines := splitParserLines(input)
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	lineCount := len(lines)
	diffs := []Diff{}
	var current *Diff
	var collected []string
	fromLinesLeft := 0
	toLinesLeft := 0

	for i := 0; i < lineCount; i++ {
		line := lines[i]
		hasNext := i+1 < lineCount
		nextLine := ""
		if hasNext {
			nextLine = lines[i+1]
		}

		if fromLinesLeft > 0 || toLinesLeft > 0 {
			marker := byte(' ')
			if len(line) > 0 {
				marker = line[0]
			}

			if marker == ' ' || marker == '+' || marker == '-' || marker == '\\' {
				collected = append(collected, line)

				if marker != '+' && marker != '\\' {
					fromLinesLeft--
				}
				if marker != '-' && marker != '\\' {
					toLinesLeft--
				}
				continue
			}

			fromLinesLeft = 0
			toLinesLeft = 0
		}

		if _, startRange, _, endRange, ok := matchChunkHeader(line); ok {
			fromLinesLeft = max(0, startRange)
			toLinesLeft = max(0, endRange)
			collected = append(collected, line)
			continue
		}

		if hasNext {
			if fromFile, ok := matchFileHeader(line, "---"); ok {
				if toFile, ok := matchFileHeader(nextLine, "+++"); ok {
					if current != nil {
						parseFileDiff(current, collected)
						diffs = append(diffs, *current)
						collected = nil
					}

					d := NewDiff(fromFile, toFile, nil)
					current = &d
					i++
					continue
				}
			}
		}

		if matchMetadataHeader(line) {
			continue
		}

		collected = append(collected, line)
	}

	if current != nil && len(collected) > 0 {
		parseFileDiff(current, collected)
		diffs = append(diffs, *current)
	}

	return diffs
}

func parseFileDiff(d *Diff, lines []string) {
	chunks := []Chunk{}
	chunkIdx := -1
	var diffLines []Line

	for _, line := range lines {
		if start, startRange, end, endRange, ok := matchChunkHeader(line); ok {
			chunks = append(chunks, Chunk{
				start:      start,
				startRange: max(0, startRange),
				end:        end,
				endRange:   max(0, endRange),
				lines:      []Line{},
			})
			chunkIdx = len(chunks) - 1
			diffLines = []Line{}
			continue
		}

		lineType := LineUnchanged
		content := line
		if len(line) > 0 {
			switch line[0] {
			case '+':
				lineType = LineAdded
				content = line[1:]
			case '-':
				lineType = LineRemoved
				content = line[1:]
			case ' ':
				lineType = LineUnchanged
				content = line[1:]
			}
		}

		diffLines = append(diffLines, NewLine(lineType, content))
		if chunkIdx >= 0 {
			chunks[chunkIdx].lines = diffLines
		}
	}

	d.chunks = chunks
}

// splitParserLines matches PHP's preg_split('(\r\n|\r|\n)', $string).
func splitParserLines(s string) []string {
	lines := make([]string, 0, strings.Count(s, "\n")+1)
	start := 0
	for i := 0; i < len(s); {
		c := s[i]
		if c == '\r' {
			lines = append(lines, s[start:i])
			if i+1 < len(s) && s[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
			start = i
		} else if c == '\n' {
			lines = append(lines, s[start:i])
			i++
			start = i
		} else {
			i++
		}
	}
	lines = append(lines, s[start:])
	return lines
}

// matchFileHeader matches PHP's #^---\h+"?(?P<file>[^\v\t"]+)# (or +++) on UTF-8 input,
// using PCRE2 non-/u classes:
//   - \h: 0x09 ('\t'), 0x20 (' '), 0xa0
//   - \v: 0x0a ('\n'), 0x0b ('\v'), 0x0c ('\f'), 0x0d ('\r'), and NEL (U+0085)
//
// One difference from PHP: the file name is text. PHP matches bytes and also ends a name at
// the byte 0x85 inside other characters, such as 內 (U+5167), which leaves invalid UTF-8 in
// [Diff.From] and [Diff.To]. Here those characters stay whole. The same header lines match:
// a name that PHP reduces to lead bytes is empty.
func matchFileHeader(line, prefix string) (string, bool) {
	if !strings.HasPrefix(line, prefix) {
		return "", false
	}

	prefixLen := len(prefix)
	hEnd := prefixLen
	for hEnd < len(line) && isHorizontalSpace(line[hEnd]) {
		hEnd++
	}
	if hEnd == prefixLen {
		return "", false
	}

	// Greedy \h+ backtracking to match PCRE2 exactly (for example "---  \"").
	for pos := hEnd; pos > prefixLen; pos-- {
		q := pos
		if q < len(line) && line[q] == '"' {
			q++
		}
		end := q
		for end < len(line) && !endsFileName(line, end) {
			_, size := utf8.DecodeRuneInString(line[end:])
			end += size
		}
		// PHP's `+` needs one byte. A name that starts with NEL leaves only its lead
		// byte there, and matches with an empty name.
		if end > q || (end == q && startsWithNEL(line, q)) {
			return line[q:end], true
		}
	}

	return "", false
}

// endsFileName reports whether the character at index i in line ends a file name
// (`[^\v\t"]`): a tab, a quote, a line break, or NEL.
func endsFileName(line string, i int) bool {
	switch line[i] {
	case '\t', '"', '\n', '\v', '\f', '\r':
		return true
	}
	return startsWithNEL(line, i)
}

// startsWithNEL reports whether line has the two bytes of U+0085 at index i.
func startsWithNEL(line string, i int) bool {
	return i+1 < len(line) && line[i] == 0xc2 && line[i+1] == 0x85
}

// matchMetadataHeader matches PHP's:
// /^(?:diff --git |index [\da-f.]+|(?:---|\+\+\+) [ab]\/)/
func matchMetadataHeader(line string) bool {
	if strings.HasPrefix(line, "diff --git ") {
		return true
	}
	if strings.HasPrefix(line, "--- a/") || strings.HasPrefix(line, "--- b/") ||
		strings.HasPrefix(line, "+++ a/") || strings.HasPrefix(line, "+++ b/") {
		return true
	}
	if strings.HasPrefix(line, "index ") {
		return len(line) > 6 && isIndexChar(line[6])
	}
	return false
}

// matchChunkHeader matches PHP's:
// /^@@\s+-(?P<start>\d+)(?:,\s*(?P<startrange>\d+))?\s+\+(?P<end>\d+)(?:,\s*(?P<endrange>\d+))?\s+@@/
func matchChunkHeader(line string) (start, startRange, end, endRange int, ok bool) {
	if !strings.HasPrefix(line, "@@") {
		return 0, 0, 0, 0, false
	}
	i := 2

	var n int
	if i, n = skipSpace(line, i); n == 0 {
		return 0, 0, 0, 0, false
	}

	if i >= len(line) || line[i] != '-' {
		return 0, 0, 0, 0, false
	}
	i++

	start, i, ok = parseDigits(line, i)
	if !ok {
		return 0, 0, 0, 0, false
	}

	startRange = 1
	if i < len(line) && line[i] == ',' {
		i++
		i, _ = skipSpace(line, i)
		startRange, i, ok = parseDigits(line, i)
		if !ok {
			return 0, 0, 0, 0, false
		}
	}

	if i, n = skipSpace(line, i); n == 0 {
		return 0, 0, 0, 0, false
	}

	if i >= len(line) || line[i] != '+' {
		return 0, 0, 0, 0, false
	}
	i++

	end, i, ok = parseDigits(line, i)
	if !ok {
		return 0, 0, 0, 0, false
	}

	endRange = 1
	if i < len(line) && line[i] == ',' {
		i++
		i, _ = skipSpace(line, i)
		endRange, i, ok = parseDigits(line, i)
		if !ok {
			return 0, 0, 0, 0, false
		}
	}

	if i, n = skipSpace(line, i); n == 0 {
		return 0, 0, 0, 0, false
	}

	if !strings.HasPrefix(line[i:], "@@") {
		return 0, 0, 0, 0, false
	}

	return start, startRange, end, endRange, true
}

func isHorizontalSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == 0xa0
}

func isPCRE2Space(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\v' || b == '\f' || b == '\r'
}

func isIndexChar(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || b == '.'
}

func skipSpace(s string, i int) (int, int) {
	start := i
	for i < len(s) && isPCRE2Space(s[i]) {
		i++
	}
	return i, i - start
}

func parseDigits(s string, i int) (int, int, bool) {
	start := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == start {
		return 0, i, false
	}
	v, err := strconv.Atoi(s[start:i])
	if err != nil {
		return math.MaxInt, i, true
	}
	return v, i, true
}
