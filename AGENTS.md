# laravel-go-diff

Go port of `sebastian/diff` 9.0.1: Myers line diff engine, configurable unified diff output builders, and structured unified diff parser, with a Laravel for Go adapter.

This package follows the bowerbird-si [package standards](https://github.com/bowerbird-si/package-kit/blob/62b7940cd78680f24d5d96e5f58a3fd860b00ba8/STANDARDS.md)
at the kit commit pinned in `kit.toml`. The skills in `.agents/skills/` teach the workflows; read the
matching one before you start:

| Task | Skill |
| --- | --- |
| Port an ability, build order, tandem ports | `port-package` |
| Conformance cases, fixtures, `parity.toml` | `php-parity` |
| A new release of sebastian/diff | `track-upstream` |
| `docs/` | `package-docs` |
| The README, badges, claims | `readme` |
| Version bumps, changelog, deprecations | `versioning` |
| Releases | `release-package` |
| Review before a release | `review-port` |
| Kit upgrades | `adopt-kit` |
| Outside issues and pull requests | `triage-contributions` |
| Framework gaps | `upstream-contribution` |

## Rules

- `scripts/kit ci` passes before every pull request.
- Every public item has a doc comment naming the PHP equivalent, with an example.
- PHP is the oracle: shared fixtures are owned by `bowerbird-si/laravel-rust-diff` and synced into
  `testdata/conformance/` with `scripts/kit parity sync`, never edited by hand.
- Implement from behaviour. sebastian/diff is BSD-3-Clause-licensed and may be translated, keeping
  its licence text in `NOTICE`; never port from php-src.
- Vendored skills in `.agents/skills/` are never edited here; `kit upgrade` replaces them.
- No telemetry, no network calls the package's purpose doesn't need.
- Maintainers' commits and pull requests carry no AI attribution: no `Co-Authored-By:` trailer naming an AI
  tool and no "Generated with …" line. `.claude/settings.json` turns Claude Code's off, and `oss-check` fails
  such a commit when its Git author name is `Bowerbird SI`. Outside contributions are welcome however they
  were written. When merging one, a maintainer may remove AI attribution from a message, keeping the original
  author and every human co-author trailer.

## Layout

| Path | What |
| --- | --- |
| `*.go` | The framework-free, stdlib-only core package `diff` |
| `laraveldiff/` | The Laravel for Go v0.4.0 integration package `laraveldiff` |
| `docs/` | User documentation, published on oss.bowerbird.si |
| `design/` | Specs and decisions |
| `testdata/conformance/` | Synced PHP parity fixtures (owned by `bowerbird-si/laravel-rust-diff`) |
| `parity.toml` | The coverage matrix |
| `kit.toml` | The kit pin and settings |
