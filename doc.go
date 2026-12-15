// Package diff is a Go port of sebastian/diff 9.0.1: Eugene W. Myers'
// linear-space line diff engine, configurable unified diff output builders
// ([StrictUnifiedDiffOutputBuilder] and [DiffOnlyOutputBuilder]), and a
// structured unified diff [Parser] producing [Diff], [Chunk], and [Line] values.
//
// This root package has no third-party dependencies and does not depend on
// Laravel for Go. For Laravel for Go service registration and environment
// configuration, import github.com/bowerbird-si/laravel-go-diff/laraveldiff.
//
// Upstream: https://github.com/sebastianbergmann/diff
package diff
