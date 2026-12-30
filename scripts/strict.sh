#!/usr/bin/env bash
#
# Keeps the stable files of the strictness suite (strict/) as the maintainer
# signed them. docs/strict.md explains the lock.
#
#   strict.sh verify [<base ref>]  check the signature and every hash
#   strict.sh report <file>        check that every stable rule ran and passed,
#                                  in the output of go test -json
#   strict.sh sign [<file> ...]    add files, renew every hash and sign
#   strict.sh remove <file> ...    take files out of the lock and sign
#
# The key of the maintainer comes from their GitHub account. An agent that
# writes to this repository cannot add a key there. STRICT_KEYS names a file
# with public keys instead, for the tests of this script.

set -euo pipefail

readonly MAINTAINER="aasanchez"
readonly KEY_NAME="ocpp-strict"
readonly NAMESPACE="ocpp-strict"
readonly LOCK="stable.lock"
# The files that judge every rule. They are locked with the first stable file.
readonly JUDGES=(prove_e2e_test.go spec.commit station_e2e_test.go)
# The files that start the engine and the CSMS. They follow the settings and
# the API of the engine, so they are not locked.
readonly STARTERS=(csms_e2e_test.go engine_e2e_test.go)

cd "$(dirname "${BASH_SOURCE[0]}")/../strict"

fail() {
  echo "strict: $*" >&2
  exit 1
}

locked_files() {
  awk '/^[0-9a-f]+  / { print $2 }' "${1:-${LOCK}}"
}

revision() {
  awk '$1 == "revision" { print $2 }' "$1"
}

public_keys() {
  if [[ -n "${STRICT_KEYS:-}" ]]; then
    cat "${STRICT_KEYS}"
  else
    gh api "users/${MAINTAINER}/ssh_signing_keys" \
      --jq ".[] | select(.title == \"${KEY_NAME}\") | .key"
  fi
}

check_signature() {
  local signers keys
  signers="$(mktemp)"
  keys="$(public_keys)" || fail "cannot read the keys of ${MAINTAINER}"
  [[ -n "${keys}" ]] ||
    fail "the account ${MAINTAINER} has no signing key named ${KEY_NAME}"
  awk -v name="${MAINTAINER}" '{ print name, $0 }' <<<"${keys}" > "${signers}"
  [[ -f "${LOCK}.sig" ]] || fail "${LOCK} has no signature"
  ssh-keygen -Y verify -f "${signers}" -I "${MAINTAINER}" -n "${NAMESPACE}" \
    -s "${LOCK}.sig" < "${LOCK}" > /dev/null 2>&1 ||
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

  # A helper in a file that is not locked could change a stable rule.
  go vet -tags=e2e "${files[@]}" "${STARTERS[@]}" ||
    fail "a stable file uses a file that is not stable"
  echo "strict: $(locked_files | wc -l | tr -d ' ') files are as signed"
}

report() {
  local file name bad=0
  [[ -s "$1" ]] || fail "no report $1"
  [[ -f "${LOCK}" ]] || return 0

  while read -r file; do
    while read -r name; do
      jq -es --arg name "${name}" '
        [.[] | select(.Test == $name or
          ((.Test // "") | startswith($name + "/"))) | .Action] |
        any(. == "pass") and all(. != "fail" and . != "skip")
      ' "$1" > /dev/null || {
        echo "strict: ${name} (${file}) did not pass" >&2
        bad=1
      }
    done < <(sed -nE 's/^func (Test[A-Za-z0-9_]+)\(t .*/\1/p' "${file}")
  done < <(locked_files | grep '\.go$')

  ((bad == 0)) || fail "a stable rule failed, was skipped or did not run"
  echo "strict: every stable rule ran and passed"
}

# write_lock <file ...> writes the lock with these files and signs it.
write_lock() {
  local key="${STRICT_KEY:-${HOME}/.ssh/${KEY_NAME}}" next=1

  [[ -f "${key}" ]] || fail "no key ${key}. docs/strict.md says how to make it"
  # Without a passphrase, every program on this computer could sign.
  ! ssh-keygen -y -P "" -f "${key}" > /dev/null 2>&1 ||
    fail "the key ${key} has no passphrase"
  [[ ! -f "${LOCK}" ]] || next=$(($(revision "${LOCK}") + 1))

  {
    echo "# The stable files of the strictness suite, with their SHA-256."
    echo "# Only the maintainer can sign a change: see docs/strict.md."
    echo "revision ${next}"
    printf '%s\n' "$@" | sort -u | xargs shasum -a 256
  } > "${LOCK}.new"

  rm -f "${LOCK}.new.sig"
  # The passphrase comes from the terminal: no key agent and no askpass.
  env -u SSH_AUTH_SOCK SSH_ASKPASS_REQUIRE="${STRICT_ASKPASS:-never}" \
    ssh-keygen -Y sign -f "${key}" -n "${NAMESPACE}" "${LOCK}.new" || {
    rm -f "${LOCK}.new"
    fail "not signed"
  }

  mv "${LOCK}.new" "${LOCK}"
  mv "${LOCK}.new.sig" "${LOCK}.sig"
  echo "strict: signed revision ${next} with $# files. Commit ${LOCK} and ${LOCK}.sig"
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

  # shellcheck disable=SC2207 # the names have no spaces
  files=($(printf '%s\n' "${files[@]}" | sort -u))
  write_lock "${files[@]}"
}

remove() {
  local file files=()
  (($# > 0)) || fail "name a file"

  while read -r file; do
    [[ " ${*##*/} " == *" ${file} "* ]] || files+=("${file}")
  done < <(locked_files)

  write_lock "${files[@]}"
}

command="${1:-}"
[[ $# -eq 0 ]] || shift

case "${command}" in
  verify) verify "$@" ;;
  report)
    [[ "$1" == /* ]] || set -- "${OLDPWD}/$1"
    report "$1"
    ;;
  sign) sign "$@" ;;
  remove) remove "$@" ;;
  *) fail "usage: strict.sh verify | report | sign | remove" ;;
esac
