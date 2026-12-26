#!/usr/bin/env bash
# Writes the test cases of each certificate, and the stories that prove them,
# as the JSON that `octane score --certificates` reads (Octane ADR 0034). The
# certification maps are the source: a section with a table is a certificate. A
# table without the column "Mandatory" holds cases that no certificate counts.
#
# Usage: scripts/certificates.sh > certificates.json
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

# rows <OCPP version> <map> prints version, certificate, case id, level and
# stories of each case. A header row says which column holds what.
rows() {
  awk -F ' *[|] *' -v version="$1" '
    /^## / { name = substr($0, 4) }
    $2 == "Test case" { delete column; for (i = 2; i < NF; i++) column[$i] = i }
    $2 ~ /^TC_/ && "Mandatory" in column {
      stories = $column["Story"]
      gsub(/`/, "", stories)
      print version "\t" name "\t" $2 "\t" $column["Mandatory"] "\t" stories
    }' "$2"
}

{
  rows 1.6 certification.md
  rows 2.0.1 certification-ocpp-2.0.1.md
  rows 2.1 certification-ocpp-2.1.md
} | jq --raw-input --null-input '
  [inputs | split("\t") | {
    ocppVersion: .[0], name: .[1],
    case: {id: .[2], mandatory: (.[3] == "M"), stories: (.[4] | split(", ") - ["-"])}
  }]
  | reduce .[] as $row ([];
      if .[-1].ocppVersion == $row.ocppVersion and .[-1].name == $row.name
      then .[-1].cases += [$row.case]
      else . + [{ocppVersion: $row.ocppVersion, name: $row.name, cases: [$row.case]}]
      end)
  | {certificates: .}'
