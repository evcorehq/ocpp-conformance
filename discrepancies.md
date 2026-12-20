# Discrepancy log

This file records every place where a target under test and the OCPP spec
disagree. A target is CitrineOS (the behaviour baseline) or the engine.

The log is empty: no discrepancy is known yet.

## The rule

When CitrineOS and the spec disagree, the engine follows the spec. The
difference goes into this log, and the maintainer is told.

A discrepancy is **simple** by default. A simple discrepancy does not stop
the work.

A discrepancy is **complex** in three cases:

1. Following the spec could fail a certification test case that CitrineOS
   passes.
2. It changes an API or stored data.
3. The spec itself can be read in two ways.

A complex discrepancy waits for the maintainer's decision. Work on other cases goes
on meanwhile.

CitrineOS code is never changed to remove a discrepancy. A spec rule that
CitrineOS breaks cannot be a stable Octane story; the engine's Go tests
cover it instead.

## Columns

| Column | Meaning |
| --- | --- |
| Id | `D-` and a three-digit number, in order: `D-001`, `D-002` |
| Date | The date the entry was logged, as `YYYY-MM-DD` |
| Version | The OCPP version: 1.6, 2.0.1 or 2.1 |
| Spec reference | The spec document and section, with the requirement id if there is one |
| Target | CitrineOS (with its version) or the engine (with its commit) |
| What the spec says | The rule, in a short paraphrase |
| What the target does | The observed behaviour |
| Kind | simple or complex, by the rule above |
| Test case | The certification test case id, or `-` |
| Story | The Octane story id, or `-` |
| State | open, decided (with the decision and its date) or closed |

## Log

| Id | Date | Version | Spec reference | Target | What the spec says | What the target does | Kind | Test case | Story | State |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
