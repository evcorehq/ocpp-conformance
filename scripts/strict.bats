#!/usr/bin/env bats
#
# Tests of strict.sh, which keeps the stable files of the strictness suite.

setup() {
  mkdir -p "${BATS_TEST_TMPDIR}/repo/scripts" "${BATS_TEST_TMPDIR}/repo/strict"
  cp "${BATS_TEST_DIRNAME}/strict.sh" "${BATS_TEST_TMPDIR}/repo/scripts"
  cd "${BATS_TEST_TMPDIR}/repo"

  local file
  for file in prove station engine csms; do
    printf '//go:build e2e\n\npackage strict_test\n' \
      > "strict/${file}_e2e_test.go"
  done
  echo 'const answer = 1' >> strict/station_e2e_test.go
  echo 0123 > strict/spec.commit
  cat > strict/boot_e2e_test.go <<'EOF'
//go:build e2e

package strict_test

import "testing"

func TestBoot(t *testing.T) { _ = answer }
EOF
  printf 'module example.com/m\n\ngo 1.26\n' > go.mod

  printf '#!/bin/sh\necho secret\n' > "${BATS_TEST_TMPDIR}/askpass"
  chmod +x "${BATS_TEST_TMPDIR}/askpass"
  export SSH_ASKPASS="${BATS_TEST_TMPDIR}/askpass" STRICT_ASKPASS=force
  export STRICT_KEY="${BATS_TEST_TMPDIR}/key"
  export STRICT_KEYS="${STRICT_KEY}.pub"
  ssh-keygen -q -t ed25519 -N secret -f "${STRICT_KEY}"

  git init --quiet
  git config user.name test
  git config user.email test@example.com
  commit
  git update-ref refs/remotes/origin/main HEAD
}

commit() {
  git add --all
  git commit --quiet --message change
}

@test "verify passes when no file is stable" {
  run scripts/strict.sh verify HEAD
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"no file is stable yet"* ]]
}

@test "verify passes on what the maintainer signed" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  run scripts/strict.sh verify HEAD
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"4 files are as signed"* ]]
}

@test "verify fails on an edited rule" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  echo '// weaker' >> strict/boot_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"boot_e2e_test.go: FAILED"* ]]
  [[ "${output}" == *"Correct the engine, not the rule"* ]]
}

@test "verify fails on an edited judge" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  echo '// weaker' >> strict/prove_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
}

@test "verify fails on a deleted rule" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  rm strict/boot_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
}

@test "verify fails when the hash is renewed without a signature" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  echo '// weaker' >> strict/boot_e2e_test.go
  local hash
  hash="$(cd strict && shasum -a 256 boot_e2e_test.go)"
  sed -i.bak "s/.*  boot_e2e_test.go/${hash}/" strict/stable.lock
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"not signed by the maintainer"* ]]
}

@test "verify fails on the signature of another key" {
  ssh-keygen -q -t ed25519 -N secret -f "${BATS_TEST_TMPDIR}/other"
  STRICT_KEY="${BATS_TEST_TMPDIR}/other" \
    scripts/strict.sh sign strict/boot_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
}

@test "verify fails when the lock is gone" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  commit
  rm strict/stable.lock strict/stable.lock.sig
  run scripts/strict.sh verify HEAD
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"stable.lock is gone"* ]]
}

@test "verify fails on an older lock" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  commit
  scripts/strict.sh sign
  commit
  git checkout --quiet HEAD~1 -- strict
  run scripts/strict.sh verify HEAD
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"is older"* ]]
}

@test "verify fails when a stable rule uses a file that is not stable" {
  sed -i.bak '/^const answer/d' strict/station_e2e_test.go
  printf '//go:build e2e\n\npackage strict_test\n\nconst answer = 1\n' \
    > strict/open_e2e_test.go
  scripts/strict.sh sign strict/boot_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"uses a file that is not stable"* ]]
}

@test "sign refuses a key without a passphrase" {
  ssh-keygen -q -t ed25519 -N "" -f "${BATS_TEST_TMPDIR}/open"
  STRICT_KEY="${BATS_TEST_TMPDIR}/open" run scripts/strict.sh sign
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"has no passphrase"* ]]
  [ ! -f strict/stable.lock ]
}

@test "sign fails without a terminal for the passphrase" {
  STRICT_ASKPASS=never run setsid scripts/strict.sh sign < /dev/null
  [ "${status}" -eq 1 ]
  [ ! -f strict/stable.lock ]
}

@test "remove takes a file out of the lock" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  scripts/strict.sh remove strict/boot_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 0 ]
  ! grep -q boot strict/stable.lock
}

@test "report passes when every stable rule passed" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  echo '{"Action":"pass","Test":"TestBoot"}' > report.json
  run scripts/strict.sh report report.json
  [ "${status}" -eq 0 ]
}

@test "report fails on a rule that was skipped, failed or did not run" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  local line
  for line in '{"Action":"skip","Test":"TestBoot"}' \
    '{"Action":"fail","Test":"TestBoot"}' \
    '{"Action":"pass","Test":"TestBootOther"}' \
    '{"Action":"pass","Test":"TestBoot"}{"Action":"skip","Test":"TestBoot/a"}'; do
    echo "${line}" > report.json
    run scripts/strict.sh report report.json
    [ "${status}" -eq 1 ]
    [[ "${output}" == *"TestBoot (boot_e2e_test.go) did not pass"* ]]
  done
}
