# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.0] - 2026-12-19

### Added

- Framework-free `diff` package porting `sebastian/diff` 9.0.1: `MyersDiff` with the linear-space
  algorithm, `Differ`, `StrictUnifiedDiffOutputBuilder`, `DiffOnlyOutputBuilder`, the `OutputBuilder`
  interface, and the unified diff `Parser` into `Diff`, `Chunk`, and `Line`.
- `laraveldiff` package for Laravel for Go v0.4.0 with `Config` and its `DIFF_*` environment variables,
  `New` to register a shared `Service`, and the package-level `Diff`, `DiffLines` and `Parse`.
- 101 shared PHP 8.5 / `sebastian/diff` 9.0.1 conformance fixtures covering all 28 abilities (26
  covered, two with documented differences).
- Documentation site pages (`docs/`), `docs/home.toml`, runnable examples and fuzz targets.
