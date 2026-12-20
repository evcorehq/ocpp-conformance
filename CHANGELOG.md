# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- `certification.md`: the 72 OCPP 1.6 certification test case ids for a
  Central System, by profile, all "not started".
- `discrepancies.md`: the empty discrepancy log, its columns and the rule
  that tells a simple discrepancy from a complex one.
- `certification.md` maps the 23 Octane 1.6 stories to the test cases they
  cover: 9 cases in full, 8 in part, and lists the 8 stories that cover no
  case.

### Build System

- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
