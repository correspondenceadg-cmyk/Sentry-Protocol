# Changelog

## v0.1.2

- Moved the npm fixtures to internal/manifest/testdata. Go runs tests
  with the working directory set to the package, so root-level
  testdata was never reachable.

## v0.1.1

- README rewritten; earlier copies were truncated by an interrupted paste.
- Added BRAND.md, CHANGELOG.md and LICENSE.

## v0.1.0

- Repository, Apache-2.0, CI on push and pull request.
- internal/manifest: package.json parsing, four dependency sections.
- internal/manifest: base-to-head diff of added and re-specified deps.
- Non-registry specifiers classified and skipped rather than scored.
- cmd/guard with version and help.
