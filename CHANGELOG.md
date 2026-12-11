# Changelog

## v0.8.3

- internal/manifest: pom.xml parser, property versions skipped.
- internal/registry: Maven Central maven-metadata.xml client.
- guard: Maven branch emits EXISTS. G1 closed: npm, PyPI, Go, Maven.

## v0.8.2

- internal/manifest: go.mod parser (require blocks and single-line).
- internal/registry: Go proxy client with uppercase module escaping.
- guard: Go branch emits EXISTS and AGE.

## v0.8.1

- internal/registry: PyPI client, 404 maps to ErrNotFound.
- guard: PyPI branch emits EXISTS, AGE and NO_SOURCE.
- cmd/guard: picks the parser by manifest filename.

## v0.8.0

- internal/manifest: requirements.txt and pyproject.toml parsers.
- Manifest and Change carry an Ecosystem so PyPI deps flow through the diff.
- G2: slopsquat-feed and slopsquat-feed-public repos created; Pages placeholder live.

## v0.7.1

- README: install block, signal list, config example, limits, badge.
- action.yml: branding icon and color for the Marketplace listing.

## v0.7.0

- internal/config: JSON config with failOn, ageDays, downloads floor,
  and an ignore list. Unknown keys and bad values are rejected.
- cmd/guard audit: reads .slopsquat.json; explicit flags override config.
- action.yml: fail-on input empty by default, so the repo config wins.

## v0.6.0

- Selftest: fixture package.json plus a workflow that runs the Action
  on a pull request and comments on a known-hallucinated dependency.

## v0.5.0

- cmd/guard audit: --fail-on none|high|critical with blocking exit code.
- action.yml: composite action, downloads and verifies the release binary.
- release.yml: builds six targets and publishes checksummed release assets.

## v0.4.0

- internal/guard: audit pipeline wiring diff, registry, score, report.
- cmd/guard audit: reads base and head package.json, prints Markdown.
- Fail-open: registry and downloads errors become warnings, never failures.

## v0.3.1

- Security: package names are validated before any HTTP request.
- Security: pushes use GIT_ASKPASS so the token never appears in argv.

## v0.3.0

- internal/score: severity-weighted verdicts PASS, WARN, FAIL.
- internal/report: marker-tagged Markdown PR comment.

## v0.2.0

- internal/registry: npm package metadata and weekly downloads.
- 404 maps to ErrNotFound; 429 and 5xx retry three times with backoff.
- Tests run against httptest, so nothing touches the network.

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
