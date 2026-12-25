#!/usr/bin/env bash
# Checks that a control adapter serves the Octane control contract against
# a running target: it registers a station of each OCPP version, sets the
# BootNotification answer of one and provisions an id token. It expects 204 for each.
#
# A target that cannot do every operation yet sets
# RIG_CONTROL_ALLOW_NOT_SUPPORTED=1 in its target.env. Then 501
# not_supported, the contract's answer for such an operation, passes too,
# and a story that needs the operation fails on its own.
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
    501)
      if [[ "${RIG_CONTROL_ALLOW_NOT_SUPPORTED:-0}" != "1" ]]; then
        echo "rig: control ${method} ${path}: HTTP 501, want 204" >&2
        return 1
      fi
      echo "rig: control ${method} ${path}: 501, not supported by this target"
      ;;
    *)
      echo "rig: control ${method} ${path}: HTTP ${status}, want 204" >&2
      return 1
      ;;
  esac
}

call PUT "/v1/stations/${station}" '{"ocppVersion":"1.6"}'
call PUT "/v1/stations/${station}/boot-notification" '{"status":"Accepted","interval":300}'
call PUT "/v1/stations/${station}201" '{"ocppVersion":"2.0.1"}'
call PUT "/v1/stations/${station}21" '{"ocppVersion":"2.1"}'
call PUT "/v1/id-tokens/${token}" '{"status":"Blocked"}'
