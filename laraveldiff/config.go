package laraveldiff

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/config"

	diff "github.com/bowerbird-si/laravel-go-diff"
)

// BuilderKind selects which built-in [diff.OutputBuilder] the Laravel service uses.
type BuilderKind string

const (
	// BuilderStrictUnified selects [diff.StrictUnifiedDiffOutputBuilder] (default).
	BuilderStrictUnified BuilderKind = "strict_unified"

	// BuilderDiffOnly selects [diff.DiffOnlyOutputBuilder].
	BuilderDiffOnly BuilderKind = "diff_only"
)

// Config holds settings for the Laravel for Go diff [Service]. Start with
// [DefaultConfig] to use PHP's sebastian/diff 9.0.1 defaults.
type Config struct {
	// Builder selects the output builder: [BuilderStrictUnified] ("strict_unified",
	// default) or [BuilderDiffOnly] ("diff_only") via DIFF_BUILDER.
	Builder BuilderKind

	// FromFile sets the `--- <fromFile>` header label for [BuilderStrictUnified]
	// (DIFF_FROM_FILE, default "Original"). Ignored when Header is non-nil.
	FromFile string

	// FromFileDate sets the optional tab-separated timestamp appended to FromFile
	// (DIFF_FROM_FILE_DATE). Ignored when Header is non-nil.
	FromFileDate *string

	// ToFile sets the `+++ <toFile>` header label for [BuilderStrictUnified]
	// (DIFF_TO_FILE, default "New"). Ignored when Header is non-nil.
	ToFile string

	// ToFileDate sets the optional tab-separated timestamp appended to ToFile
	// (DIFF_TO_FILE_DATE). Ignored when Header is non-nil.
	ToFileDate *string

	// Header sets a verbatim diff header (DIFF_HEADER). For
	// [BuilderStrictUnified] it overrides FromFile/ToFile (including when set to
	// an empty string). For [BuilderDiffOnly] it overrides [diff.DefaultHeader].
	Header *string

	// AddLineNumbers controls hunk header line numbers in [BuilderStrictUnified]
	// (DIFF_ADD_LINE_NUMBERS, default true).
	AddLineNumbers bool

	// CollapseRanges controls whether single-line hunk ranges omit `,1` in
	// [BuilderStrictUnified] (DIFF_COLLAPSE_RANGES, default true).
	CollapseRanges bool

	// CommonLineThreshold sets how many consecutive unchanged lines end a hunk
	// in [BuilderStrictUnified] (DIFF_COMMON_LINE_THRESHOLD, default 6, must be > 0).
	CommonLineThreshold int

	// ContextLines sets unchanged context lines around each change in
	// [BuilderStrictUnified] (DIFF_CONTEXT_LINES, default 3, must be >= 0).
	ContextLines int

	// EmitDiffLineEndWarning controls whether the `#Warning: Strings contain
	// different line endings!` line is rendered in [BuilderStrictUnified]
	// (DIFF_EMIT_DIFF_LINE_END_WARNING, default false).
	EmitDiffLineEndWarning bool

	// EmitNoLineEndEOFWarning controls whether `\ No newline at end of file`
	// markers are rendered in [BuilderStrictUnified]
	// (DIFF_EMIT_NO_LINE_END_EOF_WARNING, default true).
	EmitNoLineEndEOFWarning bool
}

// DefaultConfig returns a [Config] populated with sebastian/diff 9.0.1 defaults
// using [BuilderStrictUnified] with `Original` and `New` file labels.
func DefaultConfig() Config {
	return Config{
		Builder:                 BuilderStrictUnified,
		FromFile:                "Original",
		ToFile:                  "New",
		AddLineNumbers:          true,
		CollapseRanges:          true,
		CommonLineThreshold:     6,
		ContextLines:            3,
		EmitDiffLineEndWarning:  false,
		EmitNoLineEndEOFWarning: true,
	}
}

// Clone returns an independent copy of c, copying optional string pointers.
func (c Config) Clone() Config {
	c.FromFileDate = cloneStringPtr(c.FromFileDate)
	c.ToFileDate = cloneStringPtr(c.ToFileDate)
	c.Header = cloneStringPtr(c.Header)
	return c
}

// BuildOutputBuilder validates c and constructs the configured [diff.OutputBuilder].
func (c Config) BuildOutputBuilder() (diff.OutputBuilder, error) {
	switch c.Builder {
	case "", BuilderStrictUnified:
		opts := []diff.StrictUnifiedOption{
			diff.WithAddLineNumbers(c.AddLineNumbers),
			diff.WithCollapseRanges(c.CollapseRanges),
			diff.WithCommonLineThreshold(c.CommonLineThreshold),
			diff.WithContextLines(c.ContextLines),
			diff.WithEmitDiffLineEndWarning(c.EmitDiffLineEndWarning),
			diff.WithEmitNoLineEndEOFWarning(c.EmitNoLineEndEOFWarning),
		}
		if c.Header != nil {
			opts = append(opts, diff.WithHeader(*c.Header))
		} else {
			opts = append(opts, diff.WithFromFile(c.FromFile), diff.WithToFile(c.ToFile))
			if c.FromFileDate != nil {
				opts = append(opts, diff.WithFromFileDate(*c.FromFileDate))
			}
			if c.ToFileDate != nil {
				opts = append(opts, diff.WithToFileDate(*c.ToFileDate))
			}
		}
		return diff.NewStrictUnifiedDiffOutputBuilder(opts...)
	case BuilderDiffOnly:
		if c.Header != nil {
			return diff.NewDiffOnlyOutputBuilder(diff.WithDiffOnlyHeader(*c.Header)), nil
		}
		return diff.NewDiffOnlyOutputBuilder(), nil
	default:
		return nil, fmt.Errorf("%w: unknown builder %q (expected %q or %q)",
			diff.ErrConfiguration, c.Builder, BuilderStrictUnified, BuilderDiffOnly)
	}
}

// Validate checks every field in c fail-closed before constructing a [Service].
func (c Config) Validate() error {
	_, err := c.BuildOutputBuilder()
	return err
}

// Service validates c and returns a concurrency-safe [*Service].
func (c Config) Service() (*Service, error) {
	return NewService(c)
}

func (c *Config) readFrom(env *config.Env) {
	if env == nil {
		return
	}
	c.Builder = env.Value("DIFF_BUILDER", c.Builder, parseBuilderKind)
	c.FromFile = env.String("DIFF_FROM_FILE", c.FromFile)
	if v, ok := env.Lookup("DIFF_FROM_FILE_DATE"); ok {
		c.FromFileDate = new(v)
	}
	c.ToFile = env.String("DIFF_TO_FILE", c.ToFile)
	if v, ok := env.Lookup("DIFF_TO_FILE_DATE"); ok {
		c.ToFileDate = new(v)
	}
	if v, ok := env.Lookup("DIFF_HEADER"); ok {
		c.Header = new(v)
	}
	c.AddLineNumbers = env.Bool("DIFF_ADD_LINE_NUMBERS", c.AddLineNumbers)
	c.CollapseRanges = env.Bool("DIFF_COLLAPSE_RANGES", c.CollapseRanges)
	c.CommonLineThreshold = env.Value("DIFF_COMMON_LINE_THRESHOLD", c.CommonLineThreshold, parsePositiveInt)
	c.ContextLines = env.Value("DIFF_CONTEXT_LINES", c.ContextLines, parseNonNegativeInt)
	c.EmitDiffLineEndWarning = env.Bool("DIFF_EMIT_DIFF_LINE_END_WARNING", c.EmitDiffLineEndWarning)
	c.EmitNoLineEndEOFWarning = env.Bool("DIFF_EMIT_NO_LINE_END_EOF_WARNING", c.EmitNoLineEndEOFWarning)
}

func parseBuilderKind(raw string) (BuilderKind, error) {
	switch BuilderKind(strings.ToLower(strings.TrimSpace(raw))) {
	case BuilderStrictUnified:
		return BuilderStrictUnified, nil
	case BuilderDiffOnly:
		return BuilderDiffOnly, nil
	default:
		return "", errors.New("must be 'strict_unified' or 'diff_only'")
	}
}

func parsePositiveInt(raw string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 {
		return 0, errors.New("must be an integer > 0")
	}
	return v, nil
}

func parseNonNegativeInt(raw string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v < 0 {
		return 0, errors.New("must be an integer >= 0")
	}
	return v, nil
}

func cloneStringPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
