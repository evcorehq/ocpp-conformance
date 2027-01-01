#!/usr/bin/env bash
#
# Keeps the stable files of the strictness suite (strict/) as the maintainer
# signed them. docs/strict.md explains the lock.
#
#   strict.sh verify [<base ref>]  check the signature and every hash
#   strict.sh run                  run the stable rules, then the candidates
#   strict.sh report <file>        check that every stable rule ran and passed,
#                                  in the output of go test -json
#   strict.sh sign [<file> ...]    add files, renew every hash and sign
#   strict.sh remove <file> ...    take files out of the lock and sign
#
# The signature is one of GPG. The public keys of the maintainer come from their
# GitHub account. STRICT_KEYS names a file with public keys instead, for the
# tests of this script. STRICT_DIR names another strict/ folder, so that CI can
# check a pull request with the script of main.

set -euo pipefail

# A workspace could take a module from another folder, as a replace does.
export GOWORK=off

readonly MAINTAINER="aasanchez"
readonly LOCK="stable.lock"
# The files that judge every rule, and the ones that build and start the engine
# and the CSMS: with another start, every rule can seem to pass. They are locked
# with the first stable file.
readonly JUDGES=(
  ../scripts/strict-engine.sh ../scripts/strict.sh
  certificates_e2e_test.go csms_e2e_test.go engine_e2e_test.go
  prove_e2e_test.go spec.commit
  station_e2e_test.go
)

cd "${STRICT_DIR:-$(dirname "${BASH_SOURCE[0]}")/../strict}"

fail() {
  echo "strict: $*" >&2
  exit 1
}

locked_files() {
  awk '/^[0-9a-f]+  / { print $2 }' "${1:-${LOCK}}"
}

# Only a number, because bash runs a command in the text of an arithmetic.
revision() {
  awk '$1 == "revision" && $2 ~ /^[0-9]+$/ { number = $2; exit }
    END { print number + 0 }' "$1"
}

public_keys() {
  if [[ -n "${STRICT_KEYS:-}" ]]; then
    cat "${STRICT_KEYS}"
  else
    curl -fsSL "https://github.com/${MAINTAINER}.gpg"
  fi
}

check_signature() {
  local home status
  [[ -f "${LOCK}.sig" ]] || fail "${LOCK} has no signature"
  # An empty keyring, so that only the keys of the maintainer count.
  home="$(mktemp -d /tmp/strict.XXXXXX)"
  public_keys > "${home}/keys" || fail "cannot read the keys of ${MAINTAINER}"
  gpg --homedir "${home}" --batch --quiet --import "${home}/keys" 2> /dev/null ||
    fail "the account ${MAINTAINER} has no GPG key"
  status="$(gpg --homedir "${home}" --batch --status-fd 1 \
    --verify "${LOCK}.sig" "${LOCK}" 2> /dev/null)" || status=""
  rm -rf "${home}"
  # A key that expired after the signature is good. A revoked key is not.
  grep -qE '^\[GNUPG:\] (GOODSIG|EXPKEYSIG) ' <<<"${status}" ||
    fail "${LOCK} is not signed by the maintainer. Only ${MAINTAINER} can change it"
}

# An older lock has a good signature too, so a changed lock must be newer.
check_base() {
  local base
  base="$(mktemp)"
  git rev-parse --quiet --verify "$1^{commit}" > /dev/null ||
    fail "no commit $1 to compare with"
  git show "$1:./${LOCK}" > "${base}" 2> /dev/null || return 0
  [[ -f "${LOCK}" ]] || fail "${LOCK} is gone. $1 has it"
  cmp -s "${LOCK}" "${base}" ||
    (($(revision "${LOCK}") > $(revision "${base}"))) ||
    fail "${LOCK} is older than the one of $1"
}

verify() {
  local file files=()

  [[ -z "${1:-}" ]] || check_base "$1"

  if [[ ! -f "${LOCK}" ]]; then
    echo "strict: no file is stable yet"
    return
  fi

  check_signature
  grep -E '^[0-9a-f]{64}  ' "${LOCK}" | shasum -a 256 -c - > /dev/null 2>&1 || {
    grep -E '^[0-9a-f]{64}  ' "${LOCK}" | shasum -a 256 -c - 2>&1 |
      grep FAILED >&2 || true
    fail "a stable file changed. Correct the engine, not the rule." \
      "If the rule is wrong, stop and show the maintainer the text of the spec"
  }

  for file in "${JUDGES[@]}"; do
    grep -qxF "${file}" <<<"$(locked_files)" || fail "${file} is not in ${LOCK}"
  done

  while read -r file; do
    [[ "${file}" != *.go ]] || files+=("${file}")
  done < <(locked_files)

  # The hashes do not cover the code of a module. go.sum does, but not for a
  # module that comes from another place.
  ! grep -qE '^[[:space:]]*replace([[:space:]]|\()' ../go.mod ||
    fail "go.mod must not replace a module"

  # A helper in a file that is not locked could change a stable rule.
  go vet -tags=e2e "${files[@]}" ||
    fail "a stable file uses a file that is not stable"
  echo "strict: $(locked_files | wc -l | tr -d ' ') files are as signed"
}

# has_passed <test> <report> checks that the test passed, that none of its rules
# failed or was skipped, and that prove() counted all of them.
has_passed() {
  jq -es --arg name "$1" '
    [.[] | select(.Test == $name or
      ((.Test // "") | startswith($name + "/")))] |
    ([.[].Action] | any(. == "pass") and all(. != "fail" and . != "skip")) and
    any(.[]; .Test == $name and
      ((.Output // "") | test("strict: ([1-9][0-9]*) of \\1 rules proved")))
  ' "$2" > /dev/null
}

report() {
  local file name names bad=0
  [[ -s "$1" ]] || fail "no report $1"
  [[ -f "${LOCK}" ]] || return 0

  while read -r file; do
    names="$(sed -nE 's/^func (Test[A-Za-z0-9_]+)\(t .*/\1/p' "${file}")" ||
      fail "cannot read ${file}"
    for name in ${names}; do
      has_passed "${name}" "$1" || {
        echo "strict: ${name} (${file}) did not pass" >&2
        bad=1
      }
    done
  done < <(locked_files | grep '\.go$')

  ((bad == 0)) || fail "a stable rule failed, was skipped or did not run"
  echo "strict: every stable rule ran and passed"
}

# go_test <report> <file ...> runs the tests of these files. go test writes
# JSON, so that report can see a rule that did not run.
go_test() {
  local out="$1" status=0
  shift
  go test -mod=readonly -count=1 -tags=e2e -json "$@" > "${out}" || status=$?
  jq -rj 'select(.Action | endswith("output")) | .Output | select(
    test("^(=== |\\s*--- PASS)|fails on a wrong CSMS|rules proved") | not)' \
    "${out}"
  return "${status}"
}

# run keeps the stable rules apart from the candidates, so that the code of a
# candidate cannot change how a stable rule runs.
run() {
  local file stable=() open=() helpers=() status=0
  mkdir -p ../reports

  if [[ -f "${LOCK}" ]]; then
    while read -r file; do
      [[ -f "${file}" ]] || fail "strict/${file} is gone"
      stable+=("${file}")
    done < <(locked_files | grep '\.go$')
    go_test ../reports/strict-stable.json "${stable[@]}" || status=$?
    report ../reports/strict-stable.json
  fi

  for file in "${JUDGES[@]}"; do
    [[ "${file}" != *.go ]] || helpers+=("${file}")
  done
  for file in *_test.go; do
    [[ " ${helpers[*]} ${stable[*]-} " == *" ${file} "* ]] || open+=("${file}")
  done
  if ((${#open[@]} > 0)); then
    go_test ../reports/strict-candidates.json "${open[@]}" "${helpers[@]}" ||
      status=$?
  fi
  return "${status}"
}

# forget makes the GPG agent ask for the passphrase again.
forget() {
  gpgconf --reload gpg-agent
}

# write_lock signs a lock with the hashes from its standard input.
write_lock() {
  local key next=1 options=()
  key="${STRICT_KEY:-$(git config user.signingkey || true)}"
  [[ -z "${key}" ]] || options=(--local-user "${key}")
  [[ ! -f "${LOCK}" ]] || next=$(($(revision "${LOCK}") + 1))

  {
    echo "# The stable files of the strictness suite, with their SHA-256."
    echo "# Only the maintainer can sign a change: see docs/strict.md."
    echo "revision ${next}"
    cat
  } > "${LOCK}.new"

  # The agent keeps the passphrase after a release tag. Nobody may sign the
  # lock with that, and the passphrase given here serves this lock only.
  trap 'forget; rm -f "${LOCK}.new" "${LOCK}.new.sig"' EXIT
  forget
  # Without a passphrase, every program on this computer could sign.
  ! gpg --batch --yes --quiet --pinentry-mode error \
    ${options[@]+"${options[@]}"} --output "${LOCK}.new.sig" \
    --detach-sign "${LOCK}.new" 2> /dev/null ||
    fail "the GPG key signs without a passphrase"

  if [[ -t 2 ]]; then
    GPG_TTY="$(tty <&2 || true)"
    export GPG_TTY
  fi
  gpg --yes --quiet --armor ${options[@]+"${options[@]}"} \
    --output "${LOCK}.new.sig" --detach-sign "${LOCK}.new" || fail "not signed"

  mv "${LOCK}.new" "${LOCK}"
  mv "${LOCK}.new.sig" "${LOCK}.sig"
  echo "strict: signed revision ${next}. Commit ${LOCK} and ${LOCK}.sig"
}

# check_apart <locked file ...> compiles the files as CI does: the stable files
# without a candidate, and the candidates without a stable rule.
check_apart() {
  local file stable=() open=()
  command -v go > /dev/null || fail "go is not on the PATH"

  for file in "$@"; do
    [[ "${file}" != *.go ]] || stable+=("${file}")
  done
  go vet -tags=e2e "${stable[@]}" ||
    fail "not signed: a stable file uses a file that is not stable." \
      "Name that file too"

  for file in "${JUDGES[@]}"; do
    [[ "${file}" != *.go ]] || open+=("${file}")
  done
  for file in *_test.go; do
    [[ " $* ${JUDGES[*]} " == *" ${file} "* ]] || open+=("${file}")
  done
  go vet -tags=e2e "${open[@]}" ||
    fail "not signed: a candidate uses a stable rule file." \
      "Name that candidate too"
}

sign() {
  local file files=("${JUDGES[@]}")

  for file in "$@"; do
    file="$(basename "${file}")"
    [[ -f "${file}" ]] || fail "no file strict/${file}"
    files+=("${file}")
  done

  if [[ -f "${LOCK}" ]]; then
    while read -r file; do
      [[ -f "${file}" ]] || fail "strict/${file} is gone. Use remove"
      files+=("${file}")
    done < <(locked_files)
    git --no-pager diff origin/main -- "${files[@]}"
  fi

  # Each file once: go does not take a file twice.
  # shellcheck disable=SC2046 # no name has a space
  set -- $(printf '%s\n' "${files[@]}" | sort -u)
  check_apart "$@"
  shasum -a 256 "$@" | write_lock
}

# remove keeps the signed hashes of the other files. A new hash would accept a
# change that nobody read.
remove() {
  local hash file rest="" files=()
  (($# > 0)) || fail "name a file"
  [[ -f "${LOCK}" ]] || fail "no file is stable yet"
  check_signature

  while read -r hash file; do
    [[ " ${*##*/} " != *" ${file} "* ]] || continue
    rest+="${hash}  ${file}"$'\n'
    files+=("${file}")
  done < <(grep -E '^[0-9a-f]{64}  ' "${LOCK}")

  check_apart "${files[@]}"
  printf '%s' "${rest}" | write_lock
}

command="${1:-}"
[[ $# -eq 0 ]] || shift

case "${command}" in
  verify) verify "$@" ;;
  run) run ;;
  report)
    [[ "$1" == /* ]] || set -- "${OLDPWD}/$1"
    report "$1"
    ;;
  sign) sign "$@" ;;
  remove) remove "$@" ;;
  *) fail "usage: strict.sh verify | run | report | sign | remove" ;;
esac
