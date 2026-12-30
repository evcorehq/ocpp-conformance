#!/usr/bin/env bats
#
# Tests of strict-engine.sh, which builds the programs of the strictness suite.

setup() {
  cd "${BATS_TEST_TMPDIR}"
  mkdir -p out ocpp/cmd/ocpp gateway/cmd/ocpp-gateway library published
  printf 'module example.com/library\n\ngo 1.26\n' |
    tee published/go.mod > library/go.mod
  printf 'package library\n\nconst Name = "published"\n' > published/name.go
  printf 'package library\n\nconst Name = "changed"\n' > library/name.go

  cat > ocpp/go.mod <<'EOF'
module example.com/ocpp

go 1.26

require example.com/library v0.0.0

replace example.com/library => ../published
EOF
  cat > ocpp/cmd/ocpp/main.go <<'EOF'
package main

import (
	"fmt"

	"example.com/library"
)

func main() { fmt.Println(library.Name) }
EOF
  printf 'module example.com/gateway\n\ngo 1.26\n' > gateway/go.mod
  printf 'package main\n\nfunc main() {}\n' > gateway/cmd/ocpp-gateway/main.go
}

@test "builds the engine as it is" {
  "${BATS_TEST_DIRNAME}/strict-engine.sh" out ocpp gateway
  [ "$(out/core)" = published ]
  [ -x out/gateway ]
}

@test "builds the engine with the changed module" {
  "${BATS_TEST_DIRNAME}/strict-engine.sh" out ocpp gateway library
  [ "$(out/core)" = changed ]
}

@test "ends with status 3 when the module breaks its Go API" {
  printf 'package library\n' > library/name.go
  run "${BATS_TEST_DIRNAME}/strict-engine.sh" out ocpp gateway library
  [ "${status}" -eq 3 ]
}

@test "fails when the engine does not build without the change" {
  echo broken > ocpp/cmd/ocpp/main.go
  run "${BATS_TEST_DIRNAME}/strict-engine.sh" out ocpp gateway library
  [ "${status}" -ne 0 ]
  [ "${status}" -ne 3 ]
}
