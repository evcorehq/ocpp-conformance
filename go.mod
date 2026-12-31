module github.com/evcorehq/ocpp-conformance

go 1.26.0

require (
	github.com/coder/websocket v1.8.17
	github.com/evcorehq/ocpp16types v1.2.0
	github.com/evcorehq/ocppapi v0.10.1-0.20261231140254-302f4b530bb0
	github.com/evcorehq/octaneadapters v0.4.0
	google.golang.org/grpc v1.86.0
)

require github.com/evcorehq/ocpp21types v1.1.0 // indirect

require (
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.35.0 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261214173527-5f09e1c32006 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261208174415-ec42e8b014cb // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

tool github.com/evcorehq/octaneadapters/cmd/lab
