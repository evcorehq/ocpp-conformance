# The image of one program, chosen with the build argument PROGRAM: a package of
# this module, such as ./cmd/engine-adapter, or of a module in go.mod, such as
# github.com/evcorehq/octane-adapters/cmd/citrineos-adapter.
#
# The build stage compiles a static binary; the final image holds only that
# binary and the CA certificates.
ARG GO_VERSION=1.26

FROM golang:${GO_VERSION} AS build
ARG PROGRAM=./cmd/engine-adapter
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o /out/adapter ${PROGRAM}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/adapter /adapter
USER nonroot:nonroot
EXPOSE 8100 8110 8111
ENTRYPOINT ["/adapter"]
