#!/usr/bin/env bash
# Makes the TLS files of a rig run: a root certificate, and two server
# certificates for localhost that it signs, one with an RSA key and one
# with an ECDSA key. The four cipher suites that the OCPP 1.6 Security
# Whitepaper requires need both kinds (requirement A00.FR.317).
#
# Usage: rig/make-certificates.sh <directory>
#
#   ca.pem       the root certificate, for the stations
#   server.pem   both server certificates, for the CSMS
#   server.key   the private keys of both, for the CSMS
#   rsa.pem      the RSA server certificate alone
#   rsa.key      its private key
#
# Every run makes new files, valid for a week. They protect nothing: the
# keys are readable for everybody, because the programs run in containers
# under other users.
set -euo pipefail

dir="${1:?usage: rig/make-certificates.sh <directory>}"
days=7
organization="evcore conformance rig"

mkdir -p "${dir}"
cd "${dir}"

quiet_openssl() {
  local output
  if ! output="$(openssl "$@" 2>&1)"; then
    echo "${output}" >&2
    return 1
  fi
}

quiet_openssl req -x509 -newkey rsa:2048 -nodes -sha256 -days "${days}" \
  -subj "/O=${organization}/CN=Rig root" \
  -addext "basicConstraints=critical,CA:TRUE" \
  -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -keyout ca.key -out ca.pem

# The commonName is the host name of the CSMS, and organizationName is
# set (requirements A00.FR.509 and A00.FR.510).
cat >server.ext <<'EXTENSIONS'
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature,keyEncipherment
extendedKeyUsage=serverAuth
subjectAltName=DNS:localhost,IP:127.0.0.1
EXTENSIONS

sign() {
  local name="$1"
  shift
  quiet_openssl req -new -nodes "$@" \
    -subj "/O=${organization}/CN=localhost" \
    -keyout "${name}.key" -out "${name}.csr"
  quiet_openssl x509 -req -sha256 -days "${days}" -in "${name}.csr" \
    -CA ca.pem -CAkey ca.key -set_serial "0x$(openssl rand -hex 16)" \
    -extfile server.ext -out "${name}.pem"
}

sign rsa -newkey rsa:2048
sign ecdsa -newkey ec -pkeyopt ec_paramgen_curve:P-256

cat rsa.pem ecdsa.pem >server.pem
cat rsa.key ecdsa.key >server.key
rm -f ca.key ./*.csr server.ext ecdsa.pem ecdsa.key
chmod 644 ./*.pem ./*.key
