# The image of one control adapter: cmd/citrineos-adapter (the default) or
# cmd/engine-adapter, chosen with the build argument ADAPTER.
#
# The build stage compiles a static binary; the final image holds only that
# binary and the CA certificates.
ARG GO_VERSION=1.26

FROM golang:${GO_VERSION} AS build
ARG ADAPTER=citrineos-adapter
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o /out/adapter ./cmd/${ADAPTER}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/adapter /adapter
USER nonroot:nonroot
EXPOSE 8100
ENTRYPOINT ["/adapter"]
