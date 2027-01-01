# The strictness suite

`strict/` holds Go tests that prove, rule by rule, that the engine follows the
OCPP spec. They start the real core and the real gateway, with PostgreSQL and
the queue in Docker, and speak OCPP-J over a websocket as a station does.

Octane rates any CSMS with certification journeys. This suite is for this
engine only. It guards single rules, on every pull request of every repository
of the engine.

## When a stable rule fails

1. Correct the code. The rule was right before your change.
2. Do not edit, skip, rename or delete the rule, and do not change
   `stable.lock`. CI refuses it.
3. If you think that the rule is wrong, stop. Show the maintainer the text of
   the spec, the rule and what the engine does. Only the maintainer decides.

This holds for people and for coding agents.

## Candidate and stable

| State | Who can change the file | How it is marked |
| --- | --- | --- |
| Candidate | Anyone, in a pull request | It is not in `strict/stable.lock` |
| Stable | The maintainer only | `strict/stable.lock` has its SHA-256, and `strict/stable.lock.sig` the signature of the maintainer |

A candidate runs and must pass too. Only its text is open.

These files are locked with the first stable file:

- The files that judge the rules: `prove_e2e_test.go`, `station_e2e_test.go`,
  `spec.commit` and `scripts/strict.sh`.
- The files that build and start the programs: `engine_e2e_test.go`,
  `csms_e2e_test.go`, `certificates_e2e_test.go` and
  `scripts/strict-engine.sh`. With another start, every
  rule can seem to pass. So a new setting of the engine, or a change of its API,
  needs a signature too.

`go.mod` is open for new versions, but it must not replace a module. The script
reads no `go.work` file, which could take a module from another folder.

## Run it

Clone `ocpp`, `ocppgateway` and `ocpp.md` next to this repository. Docker must
run.

```sh
make test-strict
make test-strict MODULE_DIR=../ocpp201
```

The second command tests the engine with your copy of a library.

Most rules are not about security, and their stations have none. The core allows
that in OCPP 2.0.1 and 2.1 only with `OCPP_ALLOW_SECURITY_PROFILE_0=true`, so
`make` and the workflow set it.

## Write a rule

Add a `rule` to a candidate file, or start a new file `strict/<topic>_e2e_test.go`.
One file is locked as a whole, so keep one topic in a file.

| Field | What it holds |
| --- | --- |
| `version` | The subprotocol of the station |
| `source` | The requirement id, or the section or table |
| `text` | The rule, word for word. The test fails when the spec does not have it |
| `check` | What the station does, and what the engine must answer |
| `fault` | How a CSMS that breaks the rule behaves |

Each rule runs twice. The check must pass against the engine and fail against
the fault. So a check that sees nothing cannot stay.

- Quote a rule that the spec states. Do not test a rule that it only implies.
- Name the requirement in `source`, such as `B02.FR.09`. The text must then be in
  the row of that requirement.
- Use the helpers of the file itself and of the locked files. A stable file
  cannot use a candidate file.
- Read the line "fails on a wrong CSMS" with `go test -v`: it must name the
  reason that the rule is about.

## Make a file stable

Only the maintainer does this, on their own computer, with the GPG key that
signs their commits and release tags. CI reads the public key from
<https://github.com/aasanchez.gpg>.

For each file, on a branch:

```sh
scripts/strict.sh sign strict/boot_e2e_test.go
```

The script shows what changed in the files that are already stable, renews every
hash and signs. It uses `user.signingkey` of Git, or the default key of GPG.
Commit `stable.lock` and `stable.lock.sig` with the change.

Name all files that use each other in one command. The script refuses to sign
when a stable file uses a candidate, or a candidate uses a stable rule file,
because CI compiles the two groups apart.

GPG asks for the passphrase each time. The script makes the GPG agent forget it
before and after the signature, so a release tag of a moment ago does not open
the lock. If your pinentry offers to save the passphrase in the keychain, do not
accept: every program could then sign.

To accept a change to a stable file, read the diff, then run
`scripts/strict.sh sign` with no file. To take a file out of the lock, run
`scripts/strict.sh remove <file>`.

## What CI checks

The workflow [strict.yml](../.github/workflows/strict.yml) fails when:

- a stable file changed or is gone;
- `stable.lock` has no signature of the maintainer, is gone, or is older than
  the one on `main`;
- a stable rule failed, was skipped or did not run;
- a candidate rule failed.

The checks run with the `strict.sh` of `main`, so a pull request cannot change
its own judge. The stable rules run apart from the candidates: only locked files
are in that run.

A library change can break the Go API that `ocpp` uses. The engine then does
not build, and the workflow gives a warning in place of a result. The suite runs
on the pull request of `ocpp` that takes the change.

## What the lock does not stop

- An account with administrator rights can remove the workflow or the required
  check, and a pull request to this repository can edit `strict.yml`.
- A program on the computer of the maintainer can sign by itself while the GPG
  agent has the passphrase for something else, such as a release tag, when it
  calls `gpg` and not the script.

The lock makes these visible acts. It does not make them impossible.
