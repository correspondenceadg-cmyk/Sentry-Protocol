# Sentry Protocol — SlopSquat Guard

AI coding assistants invent package names that do not exist. Attackers register
those names with malware. Nothing stops the install. SlopSquat Guard audits
every dependency a pull request adds and comments on the PR.

Status: pre-release. The manifest parser and diff are implemented and tested.
The registry client, scorer, reporter and GitHub Action ship next.

Free forever: every local signal nonexistent package, brand-new package,
lookalike name, low adoption, publisher change, install script, and missing source is free on public and private repos. Only live threat-feed freshness and
org-wide policy are paid.

Install instructions land with v0.2.0, the first release that ships an Action.

Apache-2.0. See BRAND.md for the name rules.
