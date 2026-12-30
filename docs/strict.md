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

The files that judge the rules are locked with the first stable file:
`prove_e2e_test.go`, `station_e2e_test.go` and `spec.commit`. The files that
start the programs are open, because they follow the settings and the API of
the engine: `engine_e2e_test.go` and `csms_e2e_test.go`.

## Run it

Clone `ocpp`, `ocppgateway` and `ocpp.md` next to this repository. Docker must
run.

```sh
make test-strict
make test-strict MODULE_DIR=../ocpp201
```

The second command tests the engine with your copy of a library.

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
- Use the helpers of the file itself, of the two judge files and of the two
  files that start the programs. A stable file cannot use a candidate file.
- Read the line "fails on a wrong CSMS" with `go test -v`: it must name the
  reason that the rule is about.

## Make a file stable

Only the maintainer does this, on their own computer.

Once, make a key that is for this lock only. Give it a passphrase, and do not
store it in a keychain or a key agent:

```sh
ssh-keygen -t ed25519 -C ocpp-strict -f ~/.ssh/ocpp-strict
```

Add `~/.ssh/ocpp-strict.pub` to the GitHub account `aasanchez`, at
<https://github.com/settings/ssh/new>, with the title `ocpp-strict` and the key
type "Signing Key". CI reads the key from there.

Then, for each file, on a branch:

```sh
scripts/strict.sh sign strict/boot_e2e_test.go
```

The script shows what changed in the files that are already stable, renews
every hash and asks for the passphrase. Commit `stable.lock` and
`stable.lock.sig` with the change.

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

A library change can break the Go API that `ocpp` uses. The engine then does
not build, and the workflow gives a warning in place of a result. The suite runs
on the pull request of `ocpp` that takes the change.

## What the lock does not stop

An account with administrator rights can remove the workflow or the required
check. The lock makes that a visible act. It does not make it impossible.
