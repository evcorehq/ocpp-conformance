# The image of cmd/citrineos-adapter, the control adapter for CitrineOS.
#
# The build stage compiles a static binary; the final image holds only that
# binary and the CA certificates.
ARG GO_VERSION=1.26

FROM golang:${GO_VERSION} AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o /out/citrineos-adapter ./cmd/citrineos-adapter

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/citrineos-adapter /citrineos-adapter
USER nonroot:nonroot
EXPOSE 8100
ENTRYPOINT ["/citrineos-adapter"]
