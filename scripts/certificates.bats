#!/usr/bin/env bats
#
# Tests of certificates.sh, which writes the cases of each certificate as JSON.

setup() {
  mkdir "${BATS_TEST_TMPDIR}/scripts"
  cp "${BATS_TEST_DIRNAME}/certificates.sh" "${BATS_TEST_TMPDIR}/scripts"
  cd "${BATS_TEST_TMPDIR}"

  cat > certification.md <<'EOF'
## Core

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_001 | Core | M | `boot` | passes | passes |
| TC_002 | Core | O | `-` | not started | not started |
EOF

  cat > certification-ocpp-2.0.1.md <<'EOF'
## Core

| Test case | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- |
| TC_A_01 | C | `password`, `boot` | passes | passes |

### Cases that do not count

| Test case | Story | CitrineOS | Engine |
| --- | --- | --- | --- |
| TC_A_02 | `extra` | passes | passes |
EOF

  : > certification-ocpp-2.1.md
}

@test "each section of a map is a certificate with its cases" {
  run bash -c 'scripts/certificates.sh | jq --compact-output ".certificates[]"'
  [ "${status}" -eq 0 ]
  [ "${#lines[@]}" -eq 2 ]
  [ "${lines[0]}" = '{"ocppVersion":"1.6","name":"Core","cases":[{"id":"TC_001","mandatory":true,"stories":["boot"]},{"id":"TC_002","mandatory":false,"stories":[]}]}' ]
  [ "${lines[1]}" = '{"ocppVersion":"2.0.1","name":"Core","cases":[{"id":"TC_A_01","mandatory":false,"stories":["password","boot"]}]}' ]
}

@test "certificates.json follows the maps" {
  run diff <("${BATS_TEST_DIRNAME}/certificates.sh") "${BATS_TEST_DIRNAME}/../certificates.json"
  [ "${status}" -eq 0 ]
}
