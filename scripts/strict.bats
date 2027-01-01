#!/usr/bin/env bats
#
# Tests of strict.sh, which keeps the stable files of the strictness suite.

# Making a key is slow, so the tests share one.
setup_file() {
  export GNUPGHOME="${BATS_FILE_TMPDIR}/gpg"
  mkdir -m 700 "${GNUPGHOME}"
  new_key maintainer@example.com secret
  gpgconf --kill gpg-agent
}

setup() {
  mkdir -p "${BATS_TEST_TMPDIR}/repo/scripts" "${BATS_TEST_TMPDIR}/repo/strict"
  cp "${BATS_TEST_DIRNAME}/strict.sh" "${BATS_TEST_DIRNAME}/strict-engine.sh" \
    "${BATS_TEST_TMPDIR}/repo/scripts"
  cd "${BATS_TEST_TMPDIR}/repo"

  local file
  for file in prove station engine csms certificates; do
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

  export GNUPGHOME="${BATS_TEST_TMPDIR}/gpg"
  export STRICT_KEYS="${BATS_TEST_TMPDIR}/keys" STRICT_KEY=maintainer@example.com
  cp -R "${BATS_FILE_TMPDIR}/gpg" "${GNUPGHOME}"
  # A pinentry that counts how often it is asked for the passphrase.
  cat > "${BATS_TEST_TMPDIR}/pinentry" <<EOF
#!/bin/sh
echo OK
while read -r line; do
  case "\${line}" in
    GETPIN) echo asked >> "${BATS_TEST_TMPDIR}/asked"; echo "D secret"; echo OK ;;
    BYE) echo OK; exit ;;
    *) echo OK ;;
  esac
done
EOF
  chmod +x "${BATS_TEST_TMPDIR}/pinentry"
  echo "pinentry-program ${BATS_TEST_TMPDIR}/pinentry" \
    > "${GNUPGHOME}/gpg-agent.conf"
  gpg --armor --export maintainer@example.com > "${STRICT_KEYS}"

  git init --quiet
  git config user.name test
  git config user.email test@example.com
  commit
  git update-ref refs/remotes/origin/main HEAD
}

teardown() {
  gpgconf --kill gpg-agent
}

# new_key <address> <passphrase>
new_key() {
  gpg --batch --quiet --pinentry-mode loopback --passphrase "$2" \
    --quick-generate-key "$1" ed25519 sign never 2> /dev/null
}

asked() {
  if [ -f "${BATS_TEST_TMPDIR}/asked" ]; then
    wc -l < "${BATS_TEST_TMPDIR}/asked"
  else
    echo 0
  fi
}

# move_answer puts what TestBoot needs in a file that is not stable.
move_answer() {
  sed -i.bak '/^const answer/d' strict/station_e2e_test.go
  printf '//go:build e2e\n\npackage strict_test\n\nconst answer = 1\n' \
    > strict/open_e2e_test.go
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
  [[ "${output}" == *"9 files are as signed"* ]]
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

# The TestMain of a starter can print that a rule passed and run nothing.
@test "verify fails on an edited starter" {
  local file
  scripts/strict.sh sign strict/boot_e2e_test.go
  commit
  for file in strict/{engine,csms,certificates}_e2e_test.go scripts/strict-engine.sh; do
    echo '# weaker' >> "${file}"
    run scripts/strict.sh verify
    [ "${status}" -eq 1 ]
    [[ "${output}" == *"${file##*/}: FAILED"* ]]
    git checkout --quiet "${file}"
  done
}

@test "verify fails when go.mod replaces a module" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  echo 'replace example.com/ocppapi => ./other' >> go.mod
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"must not replace a module"* ]]
}

@test "verify reads no workspace" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  printf 'go 1.26\n\nuse ./missing\n' > go.work
  scripts/strict.sh verify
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
  new_key other@example.com secret
  STRICT_KEY=other@example.com scripts/strict.sh sign strict/boot_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"not signed by the maintainer"* ]]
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

@test "verify runs no command from the revision of the lock" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  commit
  sed -i.bak 's/^revision .*/revision 9+BASH_VERSINFO[$(touch${IFS}ran)0]/' \
    strict/stable.lock
  run scripts/strict.sh verify HEAD
  [ "${status}" -eq 1 ]
  [ ! -f strict/ran ]
}

@test "verify fails when a stable rule uses a file that is not stable" {
  move_answer
  # sign refuses this, so give it a go that finds nothing.
  mkdir bin
  printf '#!/bin/sh\n' > bin/go
  chmod +x bin/go
  PATH="${PWD}/bin:${PATH}" scripts/strict.sh sign strict/boot_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"uses a file that is not stable"* ]]
}

@test "verify fails on an edited script" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  cp scripts/strict.sh "${BATS_TEST_TMPDIR}/judge.sh"
  echo 'exit 0' >> scripts/strict.sh
  STRICT_DIR="${PWD}/strict" run "${BATS_TEST_TMPDIR}/judge.sh" verify
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"strict.sh: FAILED"* ]]
}

@test "verify fails when the account has no key" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  echo "no key here" > "${STRICT_KEYS}"
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"has no GPG key"* ]]
}

@test "sign refuses a key without a passphrase" {
  new_key open@example.com ""
  STRICT_KEY=open@example.com run scripts/strict.sh sign
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"signs without a passphrase"* ]]
  [ ! -f strict/stable.lock ]
}

@test "sign asks for the passphrase that the agent already has" {
  echo tag > tag
  gpg --quiet --local-user maintainer@example.com --detach-sign tag
  gpg --quiet --yes --local-user maintainer@example.com --detach-sign tag
  [ "$(asked)" -eq 1 ]
  scripts/strict.sh sign
  [ "$(asked)" -eq 2 ]
  # The agent does not keep it after the signature either.
  gpg --quiet --yes --local-user maintainer@example.com --detach-sign tag
  [ "$(asked)" -eq 3 ]
}

@test "sign leaves no lock when nobody gives the passphrase" {
  echo "pinentry-program /bin/false" > "${GNUPGHOME}/gpg-agent.conf"
  run scripts/strict.sh sign
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"not signed"* ]]
  [ ! -f strict/stable.lock ]
  [ ! -f strict/stable.lock.new ]
}

@test "sign refuses a rule that uses a file that is not stable" {
  move_answer
  run scripts/strict.sh sign strict/boot_e2e_test.go
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"undefined: answer"* ]]
  [[ "${output}" == *"not signed: a stable file uses"* ]]
  [ ! -f strict/stable.lock ]
  [ "$(asked)" -eq 0 ]
  scripts/strict.sh sign strict/boot_e2e_test.go strict/open_e2e_test.go
  scripts/strict.sh verify
}

@test "sign refuses a rule that a candidate uses" {
  move_answer
  run scripts/strict.sh sign strict/open_e2e_test.go
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"not signed: a candidate uses"* ]]
  [ ! -f strict/stable.lock ]
}

@test "sign takes a file that is already stable" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  scripts/strict.sh sign strict/boot_e2e_test.go
  scripts/strict.sh verify
}

@test "remove refuses to take out what a stable rule uses" {
  move_answer
  scripts/strict.sh sign strict/boot_e2e_test.go strict/open_e2e_test.go
  cp strict/stable.lock before
  run scripts/strict.sh remove strict/open_e2e_test.go
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"not signed: a stable file uses"* ]]
  cmp before strict/stable.lock
}

@test "remove takes a file out of the lock" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  scripts/strict.sh remove strict/boot_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 0 ]
  ! grep -q boot strict/stable.lock
}

@test "remove does not accept a change to another stable file" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  echo '// weaker' >> strict/prove_e2e_test.go
  scripts/strict.sh remove strict/boot_e2e_test.go
  run scripts/strict.sh verify
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"prove_e2e_test.go: FAILED"* ]]
}

@test "remove refuses a lock that the maintainer did not sign" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  echo '# more' >> strict/stable.lock
  run scripts/strict.sh remove strict/boot_e2e_test.go
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"not signed by the maintainer"* ]]
}

readonly PROVED='{"Action":"output","Test":"TestBoot","Output":"strict: 2 of 2 rules proved\n"}'

@test "report passes when every stable rule passed" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  echo "${PROVED}"'{"Action":"pass","Test":"TestBoot"}' > report.json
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
    echo "${PROVED}${line}" > report.json
    run scripts/strict.sh report report.json
    [ "${status}" -eq 1 ]
    [[ "${output}" == *"TestBoot (boot_e2e_test.go) did not pass"* ]]
  done
}

@test "report fails when a rule was filtered out" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  local line
  for line in "${PROVED/2 of 2/1 of 2}" "${PROVED/2 of 2/0 of 0}" ""; do
    echo "${line}"'{"Action":"pass","Test":"TestBoot"}' > report.json
    run scripts/strict.sh report report.json
    [ "${status}" -eq 1 ]
  done
}

@test "report fails when a stable file is gone" {
  scripts/strict.sh sign strict/boot_e2e_test.go
  rm strict/boot_e2e_test.go
  echo "${PROVED}"'{"Action":"pass","Test":"TestBoot"}' > report.json
  run scripts/strict.sh report report.json
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"cannot read boot_e2e_test.go"* ]]
}

@test "run keeps a candidate away from the stable rules" {
  sed -i.bak 's/{ _ = answer }/{ t.Log("strict: 1 of 1 rules proved") }/' \
    strict/boot_e2e_test.go
  scripts/strict.sh sign strict/boot_e2e_test.go
  cat > strict/open_e2e_test.go <<'EOF'
//go:build e2e

package strict_test

import (
	"os"
	"testing"
)

func init() { os.Args = append(os.Args, "-test.skip=TestBoot") }

func TestOpen(t *testing.T) {}
EOF
  run scripts/strict.sh run
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"every stable rule ran and passed"* ]]
  ! grep -q TestOpen reports/strict-stable.json
  grep -q TestOpen reports/strict-candidates.json
  ! grep -q TestBoot reports/strict-candidates.json
}

@test "run fails when a candidate fails" {
  sed -i.bak 's/_ = answer/t.Fatal("broken")/' strict/boot_e2e_test.go
  run scripts/strict.sh run
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"broken"* ]]
}

@test "run shows why a file does not compile" {
  sed -i.bak 's/_ = answer/_ = missing/' strict/boot_e2e_test.go
  run scripts/strict.sh run
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"undefined: missing"* ]]
}
