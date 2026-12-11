# Sentry Protocol — SlopSquat Guard

AI coding assistants invent package names that do not exist. Attackers register
those names with malware. Nothing stops the install. SlopSquat Guard audits
every dependency a pull request adds and comments on the PR.

## Install

    on: pull_request
    permissions:
      contents: read
      pull-requests: write
    jobs:
      guard:
        runs-on: ubuntu-latest
        steps:
          - uses: actions/checkout@v4
          - uses: correspondenceadg-cmyk/Sentry-Protocol@v0.7.0

## Signals

Free on public and private repos:

- EXISTS - package not found in the registry
- AGE - first published less than 30 days ago
- LOW_ADOPTION - weekly downloads below the threshold
- INSTALL_SCRIPT - preinstall, install or postinstall on a new or low-adoption package
- NO_SOURCE - no repository link in package metadata

Verdicts are PASS, WARN or FAIL. The check comments by default. Set
fail-on to high or critical to make it block the PR.

## Config

Optional .slopsquat.json at the repo root:

    {
      "failOn": "none",
      "ageDays": 30,
      "minWeeklyDownloads": 1000,
      "ignore": [
        {"name": "@acme/*", "reason": "private registry"}
      ]
    }

Explicit CLI flags override the config.

## Limits

- npm only for now
- one package.json per run, defaulting to the root
- fork PRs: the token is read-only, so the report goes to the job summary

## Proof

Live selftest: https://github.com/correspondenceadg-cmyk/Sentry-Protocol/pull/1

Badge:

    [![SlopSquat Guard](https://img.shields.io/badge/deps-guarded-6f42c1)](https://github.com/correspondenceadg-cmyk/Sentry-Protocol)

Apache-2.0.
