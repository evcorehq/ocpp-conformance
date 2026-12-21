#!/usr/bin/env bash
# Checks that a control adapter serves the Octane control contract against
# a running target: it registers a station, sets its BootNotification
# answer and provisions an id token. It expects 204 for each, or
# 501 not_supported: the contract's answer for an operation the target
# cannot do. A story that needs that operation then fails on its own.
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
  case "${status}" in
    204) echo "rig: control ${method} ${path}: 204" ;;
    501) echo "rig: control ${method} ${path}: 501, not supported by this target" ;;
    *)
      echo "rig: control ${method} ${path}: HTTP ${status}, want 204 or 501" >&2
      return 1
      ;;
  esac
}

call PUT "/v1/stations/${station}" '{"ocppVersion":"1.6"}'
call PUT "/v1/stations/${station}/boot-notification" '{"status":"Accepted","interval":300}'
call PUT "/v1/id-tokens/${token}" '{"status":"Blocked"}'
