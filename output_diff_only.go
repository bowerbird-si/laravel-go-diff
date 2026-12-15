// Ported from sebastian/diff 9.0.1 (src/Output/DiffOnlyOutputBuilder.php),
// licensed under the BSD-3-Clause License. See NOTICE and LICENSES/BSD-3-Clause.txt.

package diff

import "strings"

// DefaultHeader is the default header emitted by [DiffOnlyOutputBuilder],
// matching PHP's DiffOnlyOutputBuilder::__construct default parameter.
const DefaultHeader = "--- Original\n+++ New\n"

// DiffOnlyOption configures a [DiffOnlyOutputBuilder].
type DiffOnlyOption func(*diffOnlyConfig)

type diffOnlyConfig struct {
	header string
}

// WithDiffOnlyHeader sets the header prepended by [DiffOnlyOutputBuilder].
// Passing an empty string omits the header. Corresponds to the $header
// constructor parameter of DiffOnlyOutputBuilder in PHP.
func WithDiffOnlyHeader(header string) DiffOnlyOption {
	return func(cfg *diffOnlyConfig) {
		cfg.header = header
	}
}

// DiffOnlyOutputBuilder renders a loose unified diff containing only added,
// removed, and line-ending warning lines without hunk headers or line numbers.
// Corresponds to SebastianBergmann\Diff\Output\DiffOnlyOutputBuilder in PHP.
//
// It is safe for concurrent use.
type DiffOnlyOutputBuilder struct {
	header string
}

// NewDiffOnlyOutputBuilder constructs a [DiffOnlyOutputBuilder] using
// [DefaultHeader] unless overridden by [WithDiffOnlyHeader]. Corresponds to
// DiffOnlyOutputBuilder::__construct in PHP.
func NewDiffOnlyOutputBuilder(opts ...DiffOnlyOption) *DiffOnlyOutputBuilder {
	cfg := diffOnlyConfig{header: DefaultHeader}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &DiffOnlyOutputBuilder{header: cfg.header}
}

// GetDiff formats entries showing only changed lines and line-ending warnings.
// Corresponds to DiffOnlyOutputBuilder::getDiff in PHP.
func (b *DiffOnlyOutputBuilder) GetDiff(entries []Entry) string {
	var buf strings.Builder

	header := DefaultHeader
	if b != nil {
		header = b.header
	}

	if header != "" {
		buf.WriteString(header)
		if !strings.HasSuffix(header, "\n") {
			buf.WriteByte('\n')
		}
	}

	for _, entry := range entries {
		switch entry.Op {
		case Added:
			buf.WriteByte('+')
			buf.WriteString(entry.Line)
		case Removed:
			buf.WriteByte('-')
			buf.WriteString(entry.Line)
		case DiffLineEndWarning:
			buf.WriteByte(' ')
			buf.WriteString(entry.Line)
			continue
		default:
			continue
		}

		if len(entry.Line) == 0 {
			buf.WriteByte('\n')
		} else {
			last := entry.Line[len(entry.Line)-1]
			if last != '\n' && last != '\r' {
				buf.WriteByte('\n')
			}
		}
	}

	return buf.String()
}
