// Package laraveldiff integrates github.com/bowerbird-si/laravel-go-diff with
// Laravel for Go applications.
//
// Register [New] in laravel.Options.Packages to install a concurrency-safe
// [*Service] configured from DIFF_* environment variables and optional code
// callbacks, then call [From], [Diff], [DiffLines], or [Parse] from request
// handlers and jobs.
//
// Community package, not affiliated with Laravel.
package laraveldiff
