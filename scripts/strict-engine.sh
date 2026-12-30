#!/usr/bin/env bash
#
# Builds the programs that the strictness suite tests.
#
#   strict-engine.sh <out> <ocpp> <ocppgateway> [<module>]
#
# It writes the programs core and gateway to the folder <out>, from the
# folders of ocpp and ocppgateway. With a <module> folder, the programs use
# that copy of the module: this tests a change to a library before its release.
#
# It ends with status 3 when only the change to the module stops the build.
# The change then breaks the Go API, and ocpp must follow it first.

set -euo pipefail

out="$(cd "$1" && pwd)"
ocpp="$(cd "$2" && pwd)"
gateway="$(cd "$3" && pwd)"
module="${4:+$(cd "$4" && pwd)}"

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT

# build <folder ...> builds both programs with the modules in these folders.
build() {
  rm -f "${work}/go.work" "${work}/go.work.sum"
  (cd "${work}" && go work init "$@")
  (cd "${ocpp}" &&
    GOWORK="${work}/go.work" go build -o "${out}/core" ./cmd/ocpp) &&
    (cd "${gateway}" &&
      GOWORK="${work}/go.work" go build -o "${out}/gateway" ./cmd/ocpp-gateway)
}

if [[ -z "${module}" ]]; then
  build "${ocpp}" "${gateway}"
  exit
fi

if build "${ocpp}" "${gateway}" "${module}"; then
  exit
fi

build "${ocpp}" "${gateway}"
echo "strict: the engine does not build with this change of the module" >&2
exit 3
