#!/usr/bin/env bash
# Checks that a control adapter serves the Octane control contract against
# a running target: it registers a station, sets its BootNotification
# answer and provisions an id token, and expects 204 for each.
#
# Usage: rig/smoke-control.sh <control endpoint>
#
# The station and the token use their own ids, so the check does not touch
# the stations that the stories use.
set -euo pipefail

endpoint="${1:?usage: rig/smoke-control.sh <control endpoint>}"
station="RIGSMOKE01"
token="RIGSMOKE01"

call() {
  local method="$1" path="$2" body="$3" status
  status="$(curl --silent --show-error --output /dev/stderr \
    --write-out '%{http_code}' --request "${method}" \
    --header 'Content-Type: application/json' \
    --data "${body}" "${endpoint}${path}")"
  if [[ "${status}" != "204" ]]; then
    echo "rig: control ${method} ${path}: HTTP ${status}, want 204" >&2
    return 1
  fi
  echo "rig: control ${method} ${path}: 204"
}

call PUT "/v1/stations/${station}" '{"ocppVersion":"1.6"}'
call PUT "/v1/stations/${station}/boot-notification" '{"status":"Accepted","interval":300}'
call PUT "/v1/id-tokens/${token}" '{"status":"Blocked"}'
