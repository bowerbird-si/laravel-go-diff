// Ported from sebastian/diff 9.0.1 (src/MyersDiff.php),
// licensed under the BSD-3-Clause License. See NOTICE and LICENSES/BSD-3-Clause.txt.

package diff

// Op represents the operation associated with a single line or token in a diff
// script. The integer values match PHP's Differ::OLD, Differ::ADDED,
// Differ::REMOVED, Differ::DIFF_LINE_END_WARNING, and
// Differ::NO_LINE_END_EOF_WARNING constants.
type Op int

const (
	// Old marks an unchanged line or token. Corresponds to Differ::OLD in PHP.
	Old Op = 0

	// Added marks an inserted line or token. Corresponds to Differ::ADDED in PHP.
	Added Op = 1

	// Removed marks a deleted line or token. Corresponds to Differ::REMOVED in PHP.
	Removed Op = 2

	// DiffLineEndWarning marks the warning entry inserted when compared inputs
	// use different line endings. Corresponds to Differ::DIFF_LINE_END_WARNING in PHP.
	DiffLineEndWarning Op = 3

	// NoLineEndEOFWarning marks the warning entry inserted when a final line
	// lacks a trailing newline. Corresponds to Differ::NO_LINE_END_EOF_WARNING in PHP.
	NoLineEndEOFWarning Op = 4
)

// String returns a human-readable name for the diff operation.
func (o Op) String() string {
	switch o {
	case Old:
		return "old"
	case Added:
		return "added"
	case Removed:
		return "removed"
	case DiffLineEndWarning:
		return "diff_line_end_warning"
	case NoLineEndEOFWarning:
		return "no_line_end_eof_warning"
	default:
		return "unknown"
	}
}

// Entry is one element of the diff script produced by [Differ.DiffToArray],
// [Differ.DiffLinesToArray], or [MyersDiff.Calculate]. Corresponds to a
// [token, type] tuple in PHP's sebastian/diff.
type Entry struct {
	// Line is the line or token content (preserving any trailing line break).
	Line string

	// Op is the operation for this entry ([Old], [Added], [Removed],
	// [DiffLineEndWarning], or [NoLineEndEOFWarning]).
	Op Op
}

// MyersDiff implements the linear-space variant of Eugene W. Myers' 1986
// O((N + M) * D) difference algorithm ("An O(ND) Difference Algorithm and Its
// Variations", section 4b), matching PHP's SebastianBergmann\Diff\MyersDiff.
//
// The zero value is ready to use and safe for concurrent calls.
type MyersDiff struct{}

// Calculate computes a normalized edit script transforming from into to.
// Within each contiguous run of non-matching entries, all [Removed] entries are
// emitted before any [Added] entries. Corresponds to MyersDiff::calculate in PHP.
func (MyersDiff) Calculate(from, to []string) []Entry {
	var raw []Entry
	diffRange(from, 0, len(from), to, 0, len(to), &raw)
	return normalizeEntries(raw)
}

func normalizeEntries(entries []Entry) []Entry {
	n := len(entries)
	if n == 0 {
		return []Entry{}
	}

	result := make([]Entry, 0, n)
	var adds []Entry

	for i := 0; i < n; {
		if entries[i].Op == Old {
			result = append(result, entries[i])
			i++
			continue
		}

		adds = adds[:0]
		for i < n && entries[i].Op != Old {
			if entries[i].Op == Removed {
				result = append(result, entries[i])
			} else {
				adds = append(adds, entries[i])
			}
			i++
		}
		result = append(result, adds...)
	}

	return result
}

func diffRange(a []string, aLo, aHi int, b []string, bLo, bHi int, out *[]Entry) {
	// Trim common prefix.
	for aLo < aHi && bLo < bHi && a[aLo] == b[bLo] {
		*out = append(*out, Entry{Line: a[aLo], Op: Old})
		aLo++
		bLo++
	}

	// Trim common suffix; defer emission until after the middle is processed.
	var suffix []Entry
	for aLo < aHi && bLo < bHi && a[aHi-1] == b[bHi-1] {
		aHi--
		bHi--
		suffix = append(suffix, Entry{Line: a[aHi], Op: Old})
	}

	n := aHi - aLo
	m := bHi - bLo

	if n == 0 {
		for j := bLo; j < bHi; j++ {
			*out = append(*out, Entry{Line: b[j], Op: Added})
		}
	} else if m == 0 {
		for i := aLo; i < aHi; i++ {
			*out = append(*out, Entry{Line: a[i], Op: Removed})
		}
		// Both smaller ranges must be smaller than this one for the recursion to end.
	} else if xs, ys, xe, ye, ok := findMiddleSnake(a, aLo, aHi, b, bLo, bHi); ok &&
		(xs > 0 || ys > 0) && (xs < n || ys < m) {
		diffRange(a, aLo, aLo+xs, b, bLo, bLo+ys, out)

		for i := xs; i < xe; i++ {
			*out = append(*out, Entry{Line: a[aLo+i], Op: Old})
		}

		diffRange(a, aLo+xe, aHi, b, bLo+ye, bHi, out)
	} else {
		// PHP throws NoMiddleSnakeFoundException when the search finds nothing. Then, or with
		// a snake that leaves a range unchanged, the range is emitted as removed then added
		// instead of recursing forever.
		for i := aLo; i < aHi; i++ {
			*out = append(*out, Entry{Line: a[i], Op: Removed})
		}

		for j := bLo; j < bHi; j++ {
			*out = append(*out, Entry{Line: b[j], Op: Added})
		}
	}

	// Emit the deferred common suffix in original order.
	for i := len(suffix) - 1; i >= 0; i-- {
		*out = append(*out, suffix[i])
	}
}

func findMiddleSnake(a []string, aLo, aHi int, b []string, bLo, bHi int) (int, int, int, int, bool) {
	n := aHi - aLo
	m := bHi - bLo
	delta := n - m
	deltaIsOdd := (delta & 1) != 0
	maxD := (n + m + 1) / 2
	offset := maxD + 1
	size := 2*maxD + 2
	vf := make([]int, size)
	vb := make([]int, size)

	for d := 0; d <= maxD; d++ {
		// Forward pass.
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && vf[offset+k-1] < vf[offset+k+1]) {
				x = vf[offset+k+1]
			} else {
				x = vf[offset+k-1] + 1
			}

			y := x - k
			xs := x
			ys := y

			for x < n && y < m && a[aLo+x] == b[bLo+y] {
				x++
				y++
			}

			vf[offset+k] = x

			if deltaIsOdd {
				kb := delta - k
				if kb >= -(d-1) && kb <= d-1 && vf[offset+k]+vb[offset+kb] >= n {
					return xs, ys, x, y, true
				}
			}
		}

		// Backward pass.
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && vb[offset+k-1] < vb[offset+k+1]) {
				x = vb[offset+k+1]
			} else {
				x = vb[offset+k-1] + 1
			}

			y := x - k
			xs := x
			ys := y

			for x < n && y < m && a[aLo+n-1-x] == b[bLo+m-1-y] {
				x++
				y++
			}

			vb[offset+k] = x

			if !deltaIsOdd {
				kf := delta - k
				if kf >= -d && kf <= d && vf[offset+kf]+vb[offset+k] >= n {
					return n - x, m - y, n - xs, m - ys, true
				}
			}
		}
	}

	// Unreachable when n > 0 and m > 0: Myers' bidirectional search always finds an
	// overlapping path within maxD = (n + m + 1) / 2 steps.
	return 0, 0, 0, 0, false
}
