# 0001. Lock stable rules with a signature

- Status: Accepted
- Date: 2026-12-30

## Context

A fix for one rule of the spec often broke other rules. The tests did not stop
it, for two reasons:

- A pull request of a library never ran against the whole engine.
- The same change could edit the test that it broke. From 26 to 30 December
  2026, 34 of 47 Go fixes in nine repositories changed or removed lines of
  existing tests.

A review on GitHub cannot guard the tests. Coding agents write with the account
of the maintainer, and GitHub lets no author approve their own pull request.

## Decision

`strict/` holds end-to-end tests of single rules, apart from Octane. They run on
the pull requests of every repository of the engine, with the changed module.

A file becomes stable when the maintainer signs its hash with their GPG key, the
one of their commits and release tags. The script makes the GPG agent forget the
passphrase first, so each signature asks for it. CI reads the public key from the
GitHub account of the maintainer.

A second key, only for the lock, would also stop a program that calls `gpg`
while the agent has the passphrase. It costs one more key to keep, and the
signature is a visible act in any case.

[strict.md](../strict.md) has the procedure.

## Consequences

- A change to a stable rule needs the maintainer at their computer.
- A library change that breaks a stable rule fails before it is merged.
- A new release of the spec text needs a signature too, because `spec.commit`
  is locked.
- The files that start the engine are locked too, because they can fake a
  result. So a new setting of the engine needs a signature.
- An administrator can still remove the check itself.
