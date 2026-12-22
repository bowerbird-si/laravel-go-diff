// Ported from sebastian/diff 9.0.1 (src/Diff.php, src/Chunk.php, src/Line.php),
// licensed under the BSD-3-Clause License. See NOTICE and LICENSES/BSD-3-Clause.txt.

package diff

import (
	"iter"
	"slices"
)

// LineType classifies a single line inside a parsed [Chunk].
// The numeric values match PHP's Line::ADDED (1), Line::REMOVED (2), and
// Line::UNCHANGED (3).
type LineType int

const (
	// LineAdded marks an added line (`+`). Corresponds to Line::ADDED in PHP.
	LineAdded LineType = 1

	// LineRemoved marks a removed line (`-`). Corresponds to Line::REMOVED in PHP.
	LineRemoved LineType = 2

	// LineUnchanged marks an unchanged context line (` ` or unmarked).
	// Corresponds to Line::UNCHANGED in PHP.
	LineUnchanged LineType = 3
)

// String returns a human-readable name for the line type.
func (t LineType) String() string {
	switch t {
	case LineAdded:
		return "added"
	case LineRemoved:
		return "removed"
	case LineUnchanged:
		return "unchanged"
	default:
		return "unknown"
	}
}

// Line represents a single line inside a parsed unified diff [Chunk].
// Corresponds to SebastianBergmann\Diff\Line in PHP.
type Line struct {
	lineType LineType
	content  string
}

// NewLine creates a [Line] with the given type and content. Corresponds to
// Line::__construct in PHP.
func NewLine(lineType LineType, content string) Line {
	return Line{
		lineType: lineType,
		content:  content,
	}
}

// DefaultLine creates a [Line] with PHP's default constructor arguments
// ([LineUnchanged] and empty content). Corresponds to `new Line()` in PHP.
func DefaultLine() Line {
	return Line{
		lineType: LineUnchanged,
		content:  "",
	}
}

// Content returns the line's text without its leading diff marker (`+`, `-`,
// or ` `). Corresponds to Line::content in PHP.
func (l Line) Content() string {
	return l.content
}

// Type returns the line's classification ([LineAdded], [LineRemoved], or
// [LineUnchanged]). Corresponds to Line::type in PHP.
func (l Line) Type() LineType {
	return l.lineType
}

// IsAdded reports whether the line was added. Corresponds to Line::isAdded in PHP.
func (l Line) IsAdded() bool {
	return l.lineType == LineAdded
}

// IsRemoved reports whether the line was removed. Corresponds to Line::isRemoved in PHP.
func (l Line) IsRemoved() bool {
	return l.lineType == LineRemoved
}

// IsUnchanged reports whether the line is unchanged. Corresponds to
// Line::isUnchanged in PHP.
func (l Line) IsUnchanged() bool {
	return l.lineType == LineUnchanged
}

// Chunk represents a single hunk (`@@ -start,startRange +end,endRange @@`)
// inside a parsed [Diff]. Corresponds to SebastianBergmann\Diff\Chunk in PHP.
type Chunk struct {
	start      int
	startRange int
	end        int
	endRange   int
	lines      []Line
}

// NewChunk creates a [Chunk] with the given line numbers, ranges, and lines.
// The provided slice is cloned. Corresponds to Chunk::__construct in PHP.
func NewChunk(start, startRange, end, endRange int, lines []Line) Chunk {
	copied := make([]Line, len(lines))
	copy(copied, lines)
	return Chunk{
		start:      start,
		startRange: startRange,
		end:        end,
		endRange:   endRange,
		lines:      copied,
	}
}

// DefaultChunk creates a [Chunk] with PHP's default constructor values
// (start=0, startRange=1, end=0, endRange=1, lines=[]). Corresponds to
// `new Chunk()` in PHP.
func DefaultChunk() Chunk {
	return Chunk{
		start:      0,
		startRange: 1,
		end:        0,
		endRange:   1,
		lines:      []Line{},
	}
}

// Start returns the starting line number in the original file. Corresponds to
// Chunk::start in PHP.
func (c Chunk) Start() int {
	return c.start
}

// StartRange returns the line count covered in the original file. Corresponds
// to Chunk::startRange in PHP.
func (c Chunk) StartRange() int {
	return c.startRange
}

// End returns the starting line number in the new file. Corresponds to
// Chunk::end in PHP.
func (c Chunk) End() int {
	return c.end
}

// EndRange returns the line count covered in the new file. Corresponds to
// Chunk::endRange in PHP.
func (c Chunk) EndRange() int {
	return c.endRange
}

// Lines returns a cloned copy of the chunk's lines on every call. Prefer
// [Chunk.All] to iterate over large hunks without copying the slice.
// Corresponds to Chunk::lines in PHP.
func (c Chunk) Lines() []Line {
	if len(c.lines) == 0 {
		return []Line{}
	}
	return slices.Clone(c.lines)
}

// SetLines replaces the chunk's lines with a copy of lines. Corresponds to
// Chunk::setLines in PHP.
func (c *Chunk) SetLines(lines []Line) {
	if c == nil {
		return
	}
	copied := make([]Line, len(lines))
	copy(copied, lines)
	c.lines = copied
}

// All returns a zero-copy iterator over the chunk's index and [Line] pairs.
// Corresponds to Chunk::getIterator (IteratorAggregate) in PHP.
func (c Chunk) All() iter.Seq2[int, Line] {
	return func(yield func(int, Line) bool) {
		for i, line := range c.lines {
			if !yield(i, line) {
				return
			}
		}
	}
}

// Diff represents the parsed unified diff for one file pair (`from` -> `to`)
// and its [Chunk] hunks. Corresponds to SebastianBergmann\Diff\Diff in PHP.
type Diff struct {
	from   string
	to     string
	chunks []Chunk
}

// NewDiff creates a [Diff] with the given file labels and chunks. The provided
// slice (and each chunk's lines) is cloned. Corresponds to Diff::__construct in PHP.
func NewDiff(from, to string, chunks []Chunk) Diff {
	copied := cloneChunks(chunks)
	return Diff{
		from:   from,
		to:     to,
		chunks: copied,
	}
}

// From returns the original file label from the `---` header. Corresponds to
// Diff::from in PHP.
func (d Diff) From() string {
	return d.from
}

// To returns the target file label from the `+++` header. Corresponds to
// Diff::to in PHP.
func (d Diff) To() string {
	return d.to
}

// Chunks returns a deep copy of the file diff's chunks on every call. Prefer
// [Diff.All] when iterating over diffs with many hunks.
// Corresponds to Diff::chunks in PHP.
func (d Diff) Chunks() []Chunk {
	return cloneChunks(d.chunks)
}

// SetChunks replaces the file diff's chunks with a deep copy of chunks.
// Corresponds to Diff::setChunks in PHP.
func (d *Diff) SetChunks(chunks []Chunk) {
	if d == nil {
		return
	}
	d.chunks = cloneChunks(chunks)
}

// All returns an iterator over the file diff's index and [Chunk] pairs.
// Corresponds to Diff::getIterator (IteratorAggregate) in PHP.
func (d Diff) All() iter.Seq2[int, Chunk] {
	return func(yield func(int, Chunk) bool) {
		for i, chunk := range d.chunks {
			if !yield(i, NewChunk(chunk.start, chunk.startRange, chunk.end, chunk.endRange, chunk.lines)) {
				return
			}
		}
	}
}

func cloneChunks(chunks []Chunk) []Chunk {
	if len(chunks) == 0 {
		return []Chunk{}
	}
	out := make([]Chunk, len(chunks))
	for i, c := range chunks {
		out[i] = NewChunk(c.start, c.startRange, c.end, c.endRange, c.lines)
	}
	return out
}
