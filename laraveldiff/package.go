package laraveldiff

import (
	"context"
	"errors"
	"fmt"
	"slices"

	laravel "go.laravel.com"

	diff "github.com/bowerbird-si/laravel-go-diff"
)

// Service is a concurrency-safe Laravel for Go service wrapping a configured
// [*diff.Differ] and [*diff.Parser]. Construct it with [NewService],
// [Config.Service], or by registering [Package].
type Service struct {
	config  Config
	builder diff.OutputBuilder
	differ  *diff.Differ
	parser  *diff.Parser
}

// NewService validates cfg and creates a concurrency-safe [Service] holding an
// independent copy of cfg.
func NewService(cfg Config) (*Service, error) {
	cloned := cfg.Clone()
	if cloned.Builder == "" {
		cloned.Builder = BuilderStrictUnified
	}
	builder, err := cloned.BuildOutputBuilder()
	if err != nil {
		return nil, err
	}
	return &Service{
		config:  cloned,
		builder: builder,
		differ:  diff.NewDiffer(builder),
		parser:  diff.NewParser(),
	}, nil
}

// Config returns an independent copy of the service's settings, or the zero
// [Config] on a nil receiver.
func (s *Service) Config() Config {
	if s == nil {
		return Config{}
	}
	return s.config.Clone()
}

// OutputBuilder returns the configured [diff.OutputBuilder], or nil on a nil
// receiver.
func (s *Service) OutputBuilder() diff.OutputBuilder {
	if s == nil {
		return nil
	}
	return s.builder
}

// Differ returns the underlying [*diff.Differ], or nil on a nil receiver.
func (s *Service) Differ() *diff.Differ {
	if s == nil {
		return nil
	}
	return s.differ
}

// Parser returns the underlying [*diff.Parser], or nil on a nil receiver.
func (s *Service) Parser() *diff.Parser {
	if s == nil {
		return nil
	}
	return s.parser
}

// Diff computes a formatted diff between from and to using the service's
// configured output builder. Returns an error on a nil receiver.
func (s *Service) Diff(from, to string) (string, error) {
	if s == nil {
		return "", errors.New("laraveldiff: service is nil")
	}
	return s.differ.Diff(from, to), nil
}

// DiffLines computes a formatted diff between two line slices using the
// service's configured output builder. Returns an error on a nil receiver.
func (s *Service) DiffLines(from, to []string) (string, error) {
	if s == nil {
		return "", errors.New("laraveldiff: service is nil")
	}
	return s.differ.DiffLines(from, to), nil
}

// DiffToArray computes the raw diff entry script between from and to.
// Returns an error on a nil receiver.
func (s *Service) DiffToArray(from, to string) ([]diff.Entry, error) {
	if s == nil {
		return nil, errors.New("laraveldiff: service is nil")
	}
	return s.differ.DiffToArray(from, to), nil
}

// DiffLinesToArray computes the raw diff entry script between two line slices.
// Returns an error on a nil receiver.
func (s *Service) DiffLinesToArray(from, to []string) ([]diff.Entry, error) {
	if s == nil {
		return nil, errors.New("laraveldiff: service is nil")
	}
	return s.differ.DiffLinesToArray(from, to), nil
}

// Parse parses unified diff text into structured [diff.Diff] values.
// Returns an error on a nil receiver.
func (s *Service) Parse(input string) ([]diff.Diff, error) {
	if s == nil {
		return nil, errors.New("laraveldiff: service is nil")
	}
	return s.parser.Parse(input), nil
}

// Package installs a shared [*Service] into a Laravel for Go application.
// The zero value uses [DefaultConfig] with DIFF_* environment overrides.
type Package struct {
	configure []func(cfg *Config)
}

// New returns a package to install in laravel.Options.Packages. Each non-nil
// callback runs in order after DIFF_* environment variables have been read.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register installs a validated [*Service] in app. Invalid environment or
// callback settings stop application startup.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laraveldiff: package is nil")
	}
	if app == nil {
		return errors.New("laraveldiff: registrar is nil")
	}

	cfg := DefaultConfig()
	env := app.Env()
	if env == nil {
		return errors.New("laraveldiff: registrar environment is nil")
	}
	cfg.readFrom(env)
	if err := env.Err(); err != nil {
		return fmt.Errorf("laraveldiff: %w", err)
	}
	for _, change := range p.configure {
		if change != nil {
			change(&cfg)
		}
	}

	svc, err := cfg.Service()
	if err != nil {
		return fmt.Errorf("laraveldiff: %w", err)
	}
	app.Services(svc)
	return nil
}

// From returns the application's registered [*Service]. Like
// [laravel.ServicesOf], it panics if ctx has no application scope or the
// service is not registered.
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

// ConfigFrom returns an independent copy of the application's diff settings.
func ConfigFrom(ctx context.Context) Config {
	return From(ctx).Config()
}

// Diff computes a formatted diff using the application's registered [*Service].
func Diff(ctx context.Context, from, to string) (string, error) {
	return From(ctx).Diff(from, to)
}

// DiffLines computes a formatted diff between line slices using the
// application's registered [*Service].
func DiffLines(ctx context.Context, from, to []string) (string, error) {
	return From(ctx).DiffLines(from, to)
}

// Parse parses unified diff text using the application's registered [*Service].
func Parse(ctx context.Context, input string) ([]diff.Diff, error) {
	return From(ctx).Parse(input)
}
