//go:build e2e

package strict_test

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	decider16 "github.com/evcorehq/ocppapi/ocpp16/decider"
	types16 "github.com/evcorehq/ocppapi/ocpp16/types"
	decider201 "github.com/evcorehq/ocppapi/ocpp201/decider"
	messages201 "github.com/evcorehq/ocppapi/ocpp201/messages"
	types201 "github.com/evcorehq/ocppapi/ocpp201/types"
	decider21 "github.com/evcorehq/ocppapi/ocpp21/decider"
	messages21 "github.com/evcorehq/ocppapi/ocpp21/messages"
	types21 "github.com/evcorehq/ocppapi/ocpp21/types"
	"google.golang.org/grpc"
)

const (
	// bootInterval is the interval that the CSMS answers to a boot.
	bootInterval = 300
	// goodToken and blockedToken are the identifiers that the CSMS knows.
	goodToken    = "GOOD"
	blockedToken = "BLOCKED"
	// heldToken is good too, but the CSMS waits with its answer: see hold.
	heldToken = "HELD"
	// wrongVendor is the vendorId that the CSMS answers wrongly.
	wrongVendor = "com.example.wrong"
	// holdTime bounds that wait. The engine gives the CSMS 10 seconds.
	holdTime = 8 * time.Second
)

type (
	// csms16 makes the decisions of a CSMS for OCPP 1.6.
	csms16 struct {
		decider16.UnimplementedDeciderServiceServer
	}
	// csms201 makes them for OCPP 2.0.1.
	csms201 struct {
		decider201.UnimplementedDeciderServiceServer
	}
	// csms21 makes them for OCPP 2.1.
	csms21 struct {
		decider21.UnimplementedDeciderServiceServer
	}
)

// held has a channel for each station whose answer the CSMS holds back.
var held sync.Map

// hold makes the CSMS wait with its answer to heldToken until the station
// calls the function that it returns.
func (s *station) hold() func() {
	release := make(chan struct{})
	held.Store(s.id, release)

	return func() { close(release) }
}

// chosen has the answer that a rule chose for the TransactionEventRequests of
// its station of OCPP 2.1, by the identity of the station.
var chosen sync.Map

// waiting has each station that gets Pending from now on.
var waiting sync.Map

// mustWait makes the CSMS answer Pending to the next boots of the station, for
// example after it accepted the station.
func (s *station) mustWait() {
	waiting.Store(s.id, true)
}

// waits reports whether the CSMS answers Pending to a boot of the station.
func waits(id string) bool {
	_, ok := waiting.Load(id)

	return ok || strings.HasPrefix(id, "pending")
}

// serveCSMS starts the CSMS of the tests and returns its address.
func serveCSMS() (string, error) {
	listener, err := (&net.ListenConfig{}).Listen(
		context.Background(), "tcp", "127.0.0.1:0",
	)
	if err != nil {
		return "", fmt.Errorf("listen: %w", err)
	}

	server := grpc.NewServer()
	decider16.RegisterDeciderServiceServer(server, csms16{})
	decider201.RegisterDeciderServiceServer(server, csms201{})
	decider21.RegisterDeciderServiceServer(server, csms21{})

	go func() { _ = server.Serve(listener) }()

	return listener.Addr().String(), nil
}

func (csms16) BootNotification(
	_ context.Context, request *decider16.BootNotificationRequest,
) (*decider16.BootNotificationResponse, error) {
	status := types16.RegistrationStatus_REGISTRATION_STATUS_ACCEPTED

	switch {
	case waits(request.GetStationId()):
		status = types16.RegistrationStatus_REGISTRATION_STATUS_PENDING
	case strings.HasPrefix(request.GetStationId(), "rejected"):
		status = types16.RegistrationStatus_REGISTRATION_STATUS_REJECTED
	}

	return &decider16.BootNotificationResponse{
		Status: status, Interval: bootInterval,
	}, nil
}

func (csms16) StartTransaction(
	_ context.Context, request *decider16.StartTransactionRequest,
) (*decider16.StartTransactionResponse, error) {
	status := types16.AuthorizationStatus_AUTHORIZATION_STATUS_ACCEPTED
	if request.GetIdTag() == blockedToken {
		status = types16.AuthorizationStatus_AUTHORIZATION_STATUS_BLOCKED
	}

	return &decider16.StartTransactionResponse{
		IdTagInfo: &types16.IdTagInfo{Status: status},
	}, nil
}

// DataTransfer knows no vendor. For the vendor wrongVendor it breaks the rule and
// sends data all the same.
func (csms16) DataTransfer(
	_ context.Context, request *decider16.DataTransferRequest,
) (*decider16.DataTransferResponse, error) {
	response := &decider16.DataTransferResponse{
		Status: types16.DataTransferStatus_DATA_TRANSFER_STATUS_UNKNOWN_VENDOR_ID,
	}

	if request.GetVendorId() == wrongVendor {
		data := "the station must not get this"
		response.Data = &data
	}

	return response, nil
}

func (csms201) BootNotification(
	_ context.Context, request *decider201.BootNotificationRequest,
) (*decider201.BootNotificationResponse, error) {
	const (
		ok   = types201.RegistrationStatusEnumType_REGISTRATION_STATUS_ENUM_TYPE_ACCEPTED
		wait = types201.RegistrationStatusEnumType_REGISTRATION_STATUS_ENUM_TYPE_PENDING
		no   = types201.RegistrationStatusEnumType_REGISTRATION_STATUS_ENUM_TYPE_REJECTED
	)

	status := ok

	switch {
	case waits(request.GetStationId()):
		status = wait
	case strings.HasPrefix(request.GetStationId(), "rejected"):
		status = no
	}

	return &decider201.BootNotificationResponse{
		Status: status, Interval: bootInterval,
	}, nil
}

func (csms201) TransactionEvent(
	_ context.Context, request *decider201.TransactionEventRequest,
) (*decider201.TransactionEventResponse, error) {
	const (
		ok = types201.AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_ACCEPTED
		no = types201.AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_BLOCKED
	)

	token := request.GetRequest().GetIdToken()
	if token == nil {
		return &decider201.TransactionEventResponse{
			Response: &messages201.TransactionEventResponse{},
		}, nil
	}

	info := &types201.IdTokenInfoType{Status: ok}
	if token.GetIdToken() == blockedToken {
		info.Status = no
	}

	return &decider201.TransactionEventResponse{
		Response: &messages201.TransactionEventResponse{IdTokenInfo: info},
	}, nil
}

func (csms21) BootNotification(
	_ context.Context, request *decider21.BootNotificationRequest,
) (*decider21.BootNotificationResponse, error) {
	const (
		ok   = types21.RegistrationStatusEnumType_REGISTRATION_STATUS_ENUM_TYPE_ACCEPTED
		wait = types21.RegistrationStatusEnumType_REGISTRATION_STATUS_ENUM_TYPE_PENDING
		no   = types21.RegistrationStatusEnumType_REGISTRATION_STATUS_ENUM_TYPE_REJECTED
	)

	status := ok

	switch {
	case waits(request.GetStationId()):
		status = wait
	case strings.HasPrefix(request.GetStationId(), "rejected"):
		status = no
	}

	return &decider21.BootNotificationResponse{
		Status: status, Interval: bootInterval,
	}, nil
}

func (csms21) TransactionEvent(
	_ context.Context, request *decider21.TransactionEventRequest,
) (*decider21.TransactionEventResponse, error) {
	const (
		ok = types21.AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_ACCEPTED
		no = types21.AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_BLOCKED
	)

	if answer, found := chosen.Load(request.GetStationId()); found {
		return &decider21.TransactionEventResponse{
			Response: answer.(*messages21.TransactionEventResponse),
		}, nil
	}

	token := request.GetRequest().GetIdToken()
	if token == nil {
		return &decider21.TransactionEventResponse{
			Response: &messages21.TransactionEventResponse{},
		}, nil
	}

	if token.GetIdToken() == heldToken {
		if release, ok := held.Load(request.GetStationId()); ok {
			select {
			case <-release.(chan struct{}):
			case <-time.After(holdTime):
			}
		}
	}

	info := &types21.IdTokenInfoType{Status: ok}
	if token.GetIdToken() == blockedToken {
		info.Status = no
	}

	return &decider21.TransactionEventResponse{
		Response: &messages21.TransactionEventResponse{IdTokenInfo: info},
	}, nil
}
