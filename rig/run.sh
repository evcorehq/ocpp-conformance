#!/usr/bin/env bash
# Runs Octane stories against one rig target and stores the run report.
#
# Usage: rig/run.sh <target>
#
# Steps:
#   1. Build Octane at the commit in rig/octane.commit.
#   2. Make the TLS files of the run (rig/make-certificates.sh), start the
#      target with its compose file, wait until it is healthy
#      and until its OCPP-J endpoint accepts TCP connections.
#   3. When the target has a control adapter, check that it serves the
#      control contract (rig/smoke-control.sh) and pass it to Octane with
#      --control-endpoint, for the operator steps of the stories.
#      When the target has a lab (cmd/lab of octane-adapters), fetch the values
#      of the run from it and pass them to Octane with --values-file.
#   4. Run the stories in RIG_STORIES against the target, store the
#      report in results/<target>/<run id>/ and print it.
#   5. Save the target's logs in .cache/rig/<target>/logs/ and stop it.
#
# A target may hold rig/<target>/target.env, which sets its own defaults
# for the settings below. A value in the environment wins over it. The file
# holds plain KEY=value lines and # comments. It is not a shell or compose
# env file: quotes and trailing spaces stay part of the value, so write
# RIG_ENDPOINT=ws://localhost:9000, never RIG_ENDPOINT="ws://...".
#
# Settings (environment):
#   RIG_STORIES    story files, relative to the Octane checkout
#                  (default: the boot story of each OCPP version, with
#                  its prerequisite)
#   RIG_OCPP_VERSION
#                  run the stories of this OCPP version only (default: all)
#   RIG_ENDPOINT   OCPP-J endpoint of the target (default: ws://localhost:8081)
#   RIG_BASIC_AUTH_ENDPOINT
#                  OCPP-J endpoint for security profile 1 (default:
#                  RIG_ENDPOINT)
#   RIG_TLS_ENDPOINT
#                  OCPP-J endpoint with TLS, for security profile 2. Without
#                  it, Octane skips the stories that need it
#   RIG_CLIENT_CERTIFICATE_ENDPOINT
#                  the same for security profile 3 (default: RIG_TLS_ENDPOINT)
#   RIG_TLS_ECDSA_ENDPOINT, RIG_CLIENT_CERTIFICATE_ECDSA_ENDPOINT
#                  the endpoints for security profiles 2 and 3 with an ECDSA
#                  certificate, when the target has one address for each
#                  certificate (default: one address serves both)
#   OCTANE_STATION_PASSWORD
#                  password of the stations for security profiles 1 and 2,
#                  in hexadecimal form (default: a new one for each run)
#   RIG_CONTROL    control adapter endpoint (default: http://localhost:8100)
#   RIG_LAB        endpoint of the lab (default: http://localhost:8110)
#   RIG_VAT_NUMBER the VAT number that the CSMS must accept (default: the public
#                  number of a large company, because CitrineOS asks the VAT
#                  service of the European Union)
#   RIG_KEEP_UP    set to 1 to leave the target running after the run
#   RIG_CONTROL_ALLOW_NOT_SUPPORTED
#                  set to 1 when the control adapter may answer 501
#                  not_supported in the smoke check (rig/smoke-control.sh)
#   OCTANE_REPO    Octane repository URL (default: https://github.com/evcorehq/octane)
set -euo pipefail

target="${1:?usage: rig/run.sh <target>}"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
compose_file="${root}/rig/${target}/compose.yaml"

if [[ ! -f "${compose_file}" ]]; then
  echo "rig: unknown target ${target}: ${compose_file} does not exist" >&2
  exit 2
fi

for tool in git go docker openssl curl jq; do
  if ! command -v "${tool}" >/dev/null 2>&1; then
    echo "rig: ${tool} is required" >&2
    exit 2
  fi
done

# Defaults of the target, without overriding the environment.
target_env="${root}/rig/${target}/target.env"
if [[ -f "${target_env}" ]]; then
  while IFS='=' read -r key value; do
    [[ -z "${key}" || "${key}" == \#* ]] && continue
    if [[ -z "${!key:-}" ]]; then
      export "${key}=${value}"
    fi
  done <"${target_env}"
fi

octane_repo="${OCTANE_REPO:-https://github.com/evcorehq/octane}"
octane_commit="$(tr -d '[:space:]' <"${root}/rig/octane.commit")"
stories="${RIG_STORIES:-scenarios/v16/station_connection_established.story scenarios/v16/boot_sequence_accepted.story scenarios/v201/chargingstation_connection_established.story scenarios/v201/chargingstation_boot_accepted.story}"
endpoint="${RIG_ENDPOINT:-ws://localhost:8081}"
control="${RIG_CONTROL:-http://localhost:8100}"
lab="${RIG_LAB:-http://localhost:8110}"
cache="${root}/.cache/rig"
tls_dir="${cache}/tls"
octane_dir="${cache}/octane"
octane_bin="${cache}/bin/octane"
logs_dir="${cache}/${target}/logs"
report_dir="${root}/results/${target}"

# 1. Build Octane at the pinned commit.
if [[ ! -d "${octane_dir}/.git" ]]; then
  git clone --quiet --filter=blob:none "${octane_repo}" "${octane_dir}"
fi
if ! git -C "${octane_dir}" cat-file -e "${octane_commit}^{commit}" 2>/dev/null; then
  git -C "${octane_dir}" fetch --quiet origin
fi
git -C "${octane_dir}" -c advice.detachedHead=false checkout --quiet "${octane_commit}"
(cd "${octane_dir}" && go build -o "${octane_bin}" ./cmd/octane)

story_paths=()
for story in ${stories}; do
  story_paths+=("${octane_dir}/${story}")
done

compose=(docker compose --file "${compose_file}")

stop_target() {
  mkdir -p "${logs_dir}"
  "${compose[@]}" logs --no-color >"${logs_dir}/compose.log" 2>&1 || true
  if [[ "${RIG_KEEP_UP:-0}" != "1" ]]; then
    "${compose[@]}" down --volumes --remove-orphans >/dev/null 2>&1 || true
  fi
}

# 2. Start the target.
"${root}/rig/make-certificates.sh" "${tls_dir}"
trap stop_target EXIT
"${compose[@]}" up --detach --wait --quiet-pull --build

# Wait until the OCPP-J endpoint accepts TCP connections: a program without
# a health check counts as healthy as soon as it runs. A target that never
# opens it fails the run here, not at the first story. The EXIT trap still
# saves the logs and stops the target.
hostport="${endpoint#*://}"
hostport="${hostport%%/*}"
host="${hostport%:*}"
port="${hostport##*:}"
endpoint_wait=60
accepts() { (exec 3<>"/dev/tcp/${host}/${port}") 2>/dev/null; }
for _ in $(seq 1 "${endpoint_wait}"); do
  accepts && break
  sleep 1
done
if ! accepts; then
  echo "rig: ${endpoint} did not accept connections within ${endpoint_wait}s" >&2
  exit 1
fi

# 3. Check the control adapter. Stories reach it for their operator steps.
services="$("${compose[@]}" config --services)"
control_flags=()
# Not a pipe: grep -q stops at the first match, and compose would then fail on
# the closed pipe.
if grep -qx control-adapter <<<"${services}"; then
  "${root}/rig/smoke-control.sh" "${control}"
  control_flags=(--control-endpoint "${control}")
fi

# The values that change with each run: contract certificates and the locations
# of the lab.
values_flags=()
if grep -qx lab <<<"${services}"; then
  values_file="${cache}/${target}/values.json"
  mkdir -p "$(dirname "${values_file}")"
  curl --silent --show-error --fail --retry 30 --retry-delay 1 \
    --retry-all-errors --output "${values_file}.lab" "${lab}/values.json"
  jq --arg vat "${RIG_VAT_NUMBER:-IE6388047V}" '. + {"vat-number": $vat}' \
    "${values_file}.lab" >"${values_file}"
  values_flags=(--values-file "${values_file}")
fi

security_flags=()
if [[ -n "${RIG_BASIC_AUTH_ENDPOINT:-}" ]]; then
  security_flags+=(--csms-basic-auth-endpoint "${RIG_BASIC_AUTH_ENDPOINT}")
fi
if [[ -n "${RIG_TLS_ENDPOINT:-}" ]]; then
  security_flags+=(--csms-tls-endpoint "${RIG_TLS_ENDPOINT}" --csms-ca-file "${tls_dir}/ca.pem"
    --station-cert-file "${tls_dir}/station.pem" --station-key-file "${tls_dir}/station.key"
    --station-expired-cert-file "${tls_dir}/station-expired.pem"
    --station-other-cert-file "${tls_dir}/station-other.pem")
fi
if [[ -n "${RIG_CLIENT_CERTIFICATE_ENDPOINT:-}" ]]; then
  security_flags+=(--csms-client-certificate-endpoint "${RIG_CLIENT_CERTIFICATE_ENDPOINT}")
fi
if [[ -n "${RIG_TLS_ECDSA_ENDPOINT:-}" ]]; then
  security_flags+=(--csms-tls-ecdsa-endpoint "${RIG_TLS_ECDSA_ENDPOINT}")
fi
if [[ -n "${RIG_CLIENT_CERTIFICATE_ECDSA_ENDPOINT:-}" ]]; then
  security_flags+=(--csms-client-certificate-ecdsa-endpoint "${RIG_CLIENT_CERTIFICATE_ECDSA_ENDPOINT}")
fi
# The password of a run is 16 random characters. They are printable, because
# CitrineOS stores a password as text. Octane takes their hexadecimal form.
if [[ -z "${OCTANE_STATION_PASSWORD:-}" ]]; then
  OCTANE_STATION_PASSWORD="$(openssl rand -hex 8 | tr -d '\n' | od -An -v -tx1 | tr -d ' \n')"
fi
export OCTANE_STATION_PASSWORD

version_flags=()
if [[ -n "${RIG_OCPP_VERSION:-}" ]]; then
  version_flags=(--ocpp-version "${RIG_OCPP_VERSION}")
fi

# 4. Run the stories and store the report. The progress shows in the CI log how
# far a run came when it does not end in time.
mkdir -p "${report_dir}"
status=0
"${octane_bin}" \
  --config "${root}/rig/octane.yml" \
  --no-cache \
  run "${story_paths[@]}" \
  --csms-endpoint "${endpoint}" \
  "${control_flags[@]}" \
  "${values_flags[@]}" \
  "${security_flags[@]}" \
  "${version_flags[@]}" \
  --progress text \
  --report-dir "${report_dir}" || status=$?

# Print the report, so a CI log holds the whole verdict of the run.
latest="$(ls -td "${report_dir}"/*/ 2>/dev/null | head -n 1)"
for file in octane.json output.xml; do
  if [[ -n "${latest}" && -f "${latest}${file}" ]]; then
    echo "--- ${latest#"${root}/"}${file}"
    cat "${latest}${file}"
    echo
  fi
done
exit "${status}"
