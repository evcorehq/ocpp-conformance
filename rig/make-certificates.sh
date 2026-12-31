#!/usr/bin/env bash
# Makes the TLS files of a rig run: a root certificate, two server
# certificates for localhost that it signs, one with an RSA key and one
# with an ECDSA key, and the client certificate of the station. The four
# cipher suites that the OCPP 1.6 Security Whitepaper requires need both
# kinds of server certificate (requirement A00.FR.317).
#
# Usage: rig/make-certificates.sh <directory>
#
#   ca.pem       the root certificate, for the stations and the CSMS
#   ca.key       its private key, for tcsms: it signs the new
#                certificate when a station renews its certificate
#   crl.pem      the certificate revocation list of the root: it is empty. A CSMS
#                needs one to check the station certificates (A00.FR.407)
#   server.pem   both server certificates, for the CSMS
#   server.key   the private keys of both, for the CSMS
#   chain.pem    an RSA server certificate, and the intermediate CA that signed
#                it, for a CSMS that takes one certificate
#   chain.key    the private key of the server certificate
#   chain-ecdsa.pem, chain-ecdsa.key
#                the same with an ECDSA key, for a CSMS that takes one
#                certificate for each port
#   subca.key    the ECDSA key of the intermediate CA, for a CSMS that signs
#                the certificates of the stations with it
#   station.pem  the client certificate of the station, for security
#                profile 3
#   station.key  its private key
#   station-expired.pem
#                the same certificate from an earlier time: it has expired
#   station-other.pem
#                a valid certificate with the serial number of another station,
#                for the same private key
#   v2g.pem      a V2G root certificate (ISO 15118), for the CSMS and for the
#                contract certificates that the lab makes
#   v2g.key      its private key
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

quiet_openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes \
  -sha256 -days "${days}" -subj "/O=${organization}/CN=Rig V2G root" \
  -addext "basicConstraints=critical,CA:TRUE" \
  -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -keyout v2g.key -out v2g.pem

# The commonName is the host name of the CSMS, and organizationName is
# set (requirements A00.FR.509 and A00.FR.510). A station in a container reaches
# the host as host.docker.internal.
cat >server.ext <<'EXTENSIONS'
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature,keyEncipherment
extendedKeyUsage=serverAuth
subjectAltName=DNS:localhost,DNS:host.docker.internal,IP:127.0.0.1
EXTENSIONS

# The commonName is the serial number of the station, and the
# organizationName is the CPO (requirements A00.FR.404 and A00.FR.405).
cat >station.ext <<'EXTENSIONS'
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature
extendedKeyUsage=clientAuth
EXTENSIONS

cat >subca.ext <<'EXTENSIONS'
basicConstraints=critical,CA:TRUE,pathlen:0
keyUsage=critical,keyCertSign,cRLSign
subjectKeyIdentifier=hash
EXTENSIONS

# The CA that signs the next certificates.
issuer=ca

# sign <name> <extensions> <commonName> <key options...>
sign() {
  local name="$1" extensions="$2" common_name="$3"
  shift 3
  quiet_openssl req -new -nodes "$@" \
    -subj "/O=${organization}/CN=${common_name}" \
    -keyout "${name}.key" -out "${name}.csr"
  quiet_openssl x509 -req -sha256 -days "${days}" -in "${name}.csr" \
    -CA "${issuer}.pem" -CAkey "${issuer}.key" -set_serial "0x$(openssl rand -hex 16)" \
    -extfile "${extensions}" -out "${name}.pem"
}

sign rsa server.ext localhost -newkey rsa:2048
sign ecdsa server.ext localhost -newkey ec -pkeyopt ec_paramgen_curve:P-256
sign station station.ext RIG-SN-0001 -newkey ec \
  -pkeyopt ec_paramgen_curve:P-256

# The invalid certificates of the station. Only "openssl ca" sets the validity
# period in every version of OpenSSL.
cat >ca.cnf <<'CONFIGURATION'
[ca]
default_ca=rig
[rig]
database=index.txt
new_certs_dir=.
rand_serial=yes
default_md=sha256
default_crl_days=7
crlnumber=crlnumber
crl_extensions=crl
policy=any
[any]
organizationName=supplied
commonName=supplied
[crl]
authorityKeyIdentifier=keyid:always
CONFIGURATION
: >index.txt
echo 01 >crlnumber
quiet_openssl ca -batch -config ca.cnf -cert ca.pem -keyfile ca.key -notext \
  -startdate 20200101000000Z -enddate 20200201000000Z \
  -extfile station.ext -in station.csr -out station-expired.pem
# The database now holds the expired certificate, which nobody revoked.
quiet_openssl ca -config ca.cnf -cert ca.pem -keyfile ca.key -gencrl -out crl.pem
quiet_openssl req -new -key station.key \
  -subj "/O=${organization}/CN=RIG-SN-0002" -out station-other.csr
quiet_openssl x509 -req -sha256 -days "${days}" -in station-other.csr \
  -CA ca.pem -CAkey ca.key -set_serial "0x$(openssl rand -hex 16)" \
  -extfile station.ext -out station-other.pem

cat rsa.pem ecdsa.pem >server.pem
cat rsa.key ecdsa.key >server.key

# Stations send a request with an ECDSA key, and CitrineOS signs it with the
# algorithm of the request. So the intermediate CA has an ECDSA key.
sign subca subca.ext "Rig intermediate" -newkey ec \
  -pkeyopt ec_paramgen_curve:P-256
issuer=subca
sign chain server.ext localhost -newkey rsa:2048
sign chain-ecdsa server.ext localhost -newkey ec \
  -pkeyopt ec_paramgen_curve:P-256
cat subca.pem >>chain.pem
cat subca.pem >>chain-ecdsa.pem

rm -f ./*.csr ./*.ext {rsa,ecdsa}.{pem,key} subca.pem ca.cnf index.txt* crlnumber* \
  [0-9A-F]*.pem
chmod 644 ./*.pem ./*.key
