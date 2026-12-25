package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ratuhin1122/RideShare/services/driver/gen/driverv1"
	"github.com/ratuhin1122/RideShare/services/trip/gen/tripv1"
	"google.golang.org/grpc"
)

type fakeTripPreviewClient struct {
	response      *tripv1.PreviewTripResponse
	request       *tripv1.PreviewTripRequest
	err           error
	created       *tripv1.Trip
	createRequest *tripv1.CreateTripRequest
}

type fakeDriverClient struct {
	registered []*driverv1.RegisterDriverRequest
	removed    []string
	available  []*driverv1.Driver
}

func (c *fakeDriverClient) RegisterDriver(
	ctx context.Context,
	request *driverv1.RegisterDriverRequest,
	options ...grpc.CallOption,
) (*driverv1.Driver, error) {
	c.registered = append(c.registered, request)
	return &driverv1.Driver{
		Id:        request.Id,
		Name:      request.Name,
		CarType:   request.CarType,
		Latitude:  request.Latitude,
		Longitude: request.Longitude,
		Available: true,
	}, nil
}

func (c *fakeDriverClient) RemoveDriver(
	ctx context.Context,
	request *driverv1.RemoveDriverRequest,
	options ...grpc.CallOption,
) (*driverv1.RemoveDriverResponse, error) {
	c.removed = append(c.removed, request.Id)
	return &driverv1.RemoveDriverResponse{Removed: true}, nil
}

func (c *fakeDriverClient) FindAvailableDrivers(
	ctx context.Context,
	request *driverv1.FindAvailableDriversRequest,
	options ...grpc.CallOption,
) (*driverv1.FindAvailableDriversResponse, error) {
	drivers := make([]*driverv1.Driver, 0)
	for _, driver := range c.available {
		if driver.CarType == request.CarType && driver.Available {
			drivers = append(drivers, driver)
		}
	}
	return &driverv1.FindAvailableDriversResponse{Drivers: drivers}, nil
}

func (c *fakeTripPreviewClient) PreviewTrip(
	ctx context.Context,
	request *tripv1.PreviewTripRequest,
	options ...grpc.CallOption,
) (*tripv1.PreviewTripResponse, error) {
	c.request = request
	return c.response, c.err
}

func (c *fakeTripPreviewClient) CreateTrip(
	ctx context.Context,
	request *tripv1.CreateTripRequest,
	options ...grpc.CallOption,
) (*tripv1.Trip, error) {
	c.createRequest = request
	if c.created != nil {
		return c.created, c.err
	}
	return &tripv1.Trip{
		Id:             "trip-123",
		RiderId:        request.RiderId,
		FareId:         request.FareId,
		VehicleType:    request.VehicleType,
		Pickup:         request.Pickup,
		Destination:    request.Destination,
		FareMinorUnits: 365,
		CurrencyCode:   "USD",
		Status:         "CREATED",
	}, c.err
}

func TestHealth(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
	if body := strings.TrimSpace(response.Body.String()); body != `{"status":"ok"}` {
		t.Fatalf("body = %q, want {\"status\":\"ok\"}", body)
	}
}

func TestHealthRejectsNonGetMethods(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodPost, "/health", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if allow := response.Header().Get("Allow"); allow != "GET, OPTIONS" {
		t.Fatalf("Allow = %q, want GET, OPTIONS", allow)
	}
}

func TestCORSAllowsConfiguredFrontend(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodOptions, "/health", nil)
	request.Header.Set("Origin", defaultFrontendOrigin)
	request.Header.Set("Access-Control-Request-Method", "GET")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if allowOrigin := response.Header().Get("Access-Control-Allow-Origin"); allowOrigin != defaultFrontendOrigin {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", allowOrigin, defaultFrontendOrigin)
	}
	if allowMethods := response.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(allowMethods, "GET") {
		t.Fatalf("Access-Control-Allow-Methods = %q, want it to include GET", allowMethods)
	}
	if vary := response.Header().Get("Vary"); vary != "Origin" {
		t.Fatalf("Vary = %q, want Origin", vary)
	}
}

func TestCORSRejectsUnconfiguredFrontendPreflight(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodOptions, "/health", nil)
	request.Header.Set("Origin", "https://untrusted.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}
	if allowOrigin := response.Header().Get("Access-Control-Allow-Origin"); allowOrigin != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want no allowed origin", allowOrigin)
	}
}

func TestTripPreview(t *testing.T) {
	fakeClient := &fakeTripPreviewClient{
		response: &tripv1.PreviewTripResponse{
			DistanceMeters:          754,
			DurationSeconds:         60,
			EstimatedFareMinorUnits: 365,
			CurrencyCode:            "USD",
			FareId:                  "fare-123",
			Route: []*tripv1.GeoPoint{
				{Latitude: 24.8949, Longitude: 91.8687},
				{Latitude: 24.9, Longitude: 91.87},
			},
			Fares: []*tripv1.FareOption{
				{VehicleType: tripv1.VehicleType_VEHICLE_TYPE_SEDAN, FareMinorUnits: 365, CurrencyCode: "USD"},
				{VehicleType: tripv1.VehicleType_VEHICLE_TYPE_SUV, FareMinorUnits: 548, CurrencyCode: "USD"},
				{VehicleType: tripv1.VehicleType_VEHICLE_TYPE_VAN, FareMinorUnits: 676, CurrencyCode: "USD"},
			},
		},
	}
	handler := newHandlerWithTrip(defaultFrontendOrigin, fakeClient)
	request := httptest.NewRequest(
		http.MethodPost,
		"/trip/preview",
		strings.NewReader(`{"pickup":{"latitude":24.8949,"longitude":91.8687},"destination":{"latitude":24.9,"longitude":91.87}}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	if fakeClient.request == nil ||
		fakeClient.request.Pickup.Latitude != 24.8949 ||
		fakeClient.request.Destination.Latitude != 24.9 {
		t.Fatalf("unexpected gRPC request: %+v", fakeClient.request)
	}

	var body previewTripResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.DistanceMeters != 754 || body.FareID != "fare-123" || len(body.Fares) != 3 {
		t.Fatalf("unexpected response: %+v", body)
	}
	if body.Fares[0].VehicleType != "SEDAN" {
		t.Fatalf("Sedan vehicle type = %q, want SEDAN", body.Fares[0].VehicleType)
	}
}

func TestTripPreviewRequiresCoordinates(t *testing.T) {
	handler := newHandlerWithTrip(defaultFrontendOrigin, &fakeTripPreviewClient{})
	request := httptest.NewRequest(http.MethodPost, "/trip/preview", strings.NewReader(`{"pickup":{},"destination":{}}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want BadRequest", response.Code)
	}
}

func TestCreateTrip(t *testing.T) {
	fakeClient := &fakeTripPreviewClient{}
	handler := newHandlerWithTrip(defaultFrontendOrigin, fakeClient)
	request := httptest.NewRequest(
		http.MethodPost,
		"/trip/create",
		strings.NewReader(`{"riderId":"rider-1","fareId":"fare-123","vehicleType":"SEDAN","pickup":{"latitude":24.8949,"longitude":91.8687},"destination":{"latitude":24.9,"longitude":91.87}}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusCreated, response.Body.String())
	}
	if fakeClient.createRequest == nil || fakeClient.createRequest.VehicleType != tripv1.VehicleType_VEHICLE_TYPE_SEDAN {
		t.Fatalf("unexpected create gRPC request: %+v", fakeClient.createRequest)
	}

	var body createdTripResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.ID != "trip-123" || body.Status != "CREATED" {
		t.Fatalf("unexpected created trip: %+v", body)
	}
}

func TestRiderWebSocketConnect(t *testing.T) {
	handler := newHandlerWithServices(defaultFrontendOrigin, nil, nil)
	server := httptest.NewServer(handler)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rider"
	connection, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial rider websocket: %v", err)
	}
	defer connection.Close()

	var message map[string]string
	if err := connection.ReadJSON(&message); err != nil {
		t.Fatalf("read rider websocket message: %v", err)
	}
	if message["type"] != "connected" || message["role"] != "rider" {
		t.Fatalf("unexpected rider websocket message: %+v", message)
	}
}

func TestDriverWebSocketRegistersAndRemoves(t *testing.T) {
	fakeDriver := &fakeDriverClient{}
	handler := newHandlerWithServices(defaultFrontendOrigin, nil, fakeDriver)
	server := httptest.NewServer(handler)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") +
		"/ws/driver?id=driver-1&name=Alex&carType=SUV&latitude=24.8949&longitude=91.8687"
	connection, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial driver websocket: %v", err)
	}

	var message map[string]any
	if err := connection.ReadJSON(&message); err != nil {
		t.Fatalf("read driver websocket message: %v", err)
	}
	if message["type"] != "registered" {
		t.Fatalf("unexpected driver websocket message: %+v", message)
	}
	if len(fakeDriver.registered) != 1 {
		t.Fatalf("registered count = %d, want 1", len(fakeDriver.registered))
	}

	if err := connection.Close(); err != nil {
		t.Fatalf("close driver websocket: %v", err)
	}

	deadline := time.Now().Add(time.Second)
	for len(fakeDriver.removed) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if len(fakeDriver.removed) != 1 || fakeDriver.removed[0] != "driver-1" {
		t.Fatalf("removed IDs = %+v, want driver-1", fakeDriver.removed)
	}
}

func TestDriverReconnectKeepsDriverRegistered(t *testing.T) {
	fakeDriver := &fakeDriverClient{}
	hub := newWebsocketHub(defaultFrontendOrigin, fakeDriver)
	server := httptest.NewServer(http.HandlerFunc(hub.handleDriver))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "?id=driver-1"
	connect := func() *websocket.Conn {
		connection, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatalf("dial driver websocket: %v", err)
		}
		var message map[string]any
		if err := connection.ReadJSON(&message); err != nil {
			t.Fatalf("read driver websocket message: %v", err)
		}
		return connection
	}
	oldConnection := connect()
	newConnection := connect()
	defer newConnection.Close()
	oldConnection.Close()

	connectedSockets := func() int {
		hub.registrationMu.Lock()
		defer hub.registrationMu.Unlock()
		return len(hub.driverSockets)
	}
	deadline := time.Now().Add(time.Second)
	for connectedSockets() != 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if count := connectedSockets(); count != 1 {
		t.Fatalf("connected sockets = %d, want 1", count)
	}
	if len(fakeDriver.removed) != 0 {
		t.Fatalf("removed IDs = %+v, want none", fakeDriver.removed)
	}
}

func TestTripDispatchRejectsDisconnectedDriver(t *testing.T) {
	handler := newHandlerWithServices(defaultFrontendOrigin, nil, nil)
	request := httptest.NewRequest(
		http.MethodPost,
		"/internal/trips/dispatch",
		strings.NewReader(`{"driverId":"missing","trip":{"id":"trip-1"}}`),
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want NotFound", response.Code)
	}
}

func TestTripAnswerAcceptCountsOnlyOnce(t *testing.T) {
	fakeDriver := &fakeDriverClient{}
	hub := newWebsocketHub(defaultFrontendOrigin, fakeDriver)
	mux := http.NewServeMux()
	mux.HandleFunc("/ws/rider", hub.handleRider)
	mux.HandleFunc("/ws/driver", hub.handleDriver)
	server := httptest.NewServer(mux)
	defer server.Close()

	riderURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rider"
	rider, _, err := websocket.DefaultDialer.Dial(riderURL, nil)
	if err != nil {
		t.Fatalf("dial rider websocket: %v", err)
	}
	defer rider.Close()
	var riderConnected map[string]any
	if err := rider.ReadJSON(&riderConnected); err != nil {
		t.Fatalf("read rider connected: %v", err)
	}

	driverURL := "ws" + strings.TrimPrefix(server.URL, "http") +
		"/ws/driver?id=driver-1&name=Alex&carType=SEDAN&latitude=24.8949&longitude=91.8687"
	driver, _, err := websocket.DefaultDialer.Dial(driverURL, nil)
	if err != nil {
		t.Fatalf("dial driver websocket: %v", err)
	}
	defer driver.Close()
	var registered map[string]any
	if err := driver.ReadJSON(&registered); err != nil {
		t.Fatalf("read registered: %v", err)
	}

	trip := map[string]any{
		"id":          "trip-1",
		"vehicleType": "SEDAN",
	}
	if err := hub.dispatchTrip("driver-1", trip); err != nil {
		t.Fatalf("dispatchTrip returned error: %v", err)
	}
	var request map[string]any
	if err := driver.ReadJSON(&request); err != nil {
		t.Fatalf("read trip request: %v", err)
	}

	if err := driver.WriteJSON(map[string]any{
		"type":   "trip.answer",
		"tripId": "trip-1",
		"answer": "ACCEPT",
	}); err != nil {
		t.Fatalf("write first answer: %v", err)
	}
	var result map[string]any
	if err := driver.ReadJSON(&result); err != nil {
		t.Fatalf("read answer result: %v", err)
	}
	if result["accepted"] != true {
		t.Fatalf("first answer result = %+v", result)
	}

	var riderAnswer map[string]any
	if err := rider.ReadJSON(&riderAnswer); err != nil {
		t.Fatalf("read rider answer: %v", err)
	}
	if riderAnswer["answer"] != "ACCEPT" {
		t.Fatalf("rider answer = %+v", riderAnswer)
	}

	if err := driver.WriteJSON(map[string]any{
		"type":   "trip.answer",
		"tripId": "trip-1",
		"answer": "DECLINE",
	}); err != nil {
		t.Fatalf("write duplicate answer: %v", err)
	}
	if err := driver.ReadJSON(&result); err != nil {
		t.Fatalf("read duplicate answer result: %v", err)
	}
	if result["accepted"] != false {
		t.Fatalf("duplicate answer result = %+v, want rejected", result)
	}
}

func TestTripOfferTimeoutBroadcastsNoDrivers(t *testing.T) {
	fakeDriver := &fakeDriverClient{}
	hub := newWebsocketHub(defaultFrontendOrigin, fakeDriver)
	hub.offerTimeout = 20 * time.Millisecond

	mux := http.NewServeMux()
	mux.HandleFunc("/ws/rider", hub.handleRider)
	mux.HandleFunc("/ws/driver", hub.handleDriver)
	server := httptest.NewServer(mux)
	defer server.Close()

	riderURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rider"
	rider, _, err := websocket.DefaultDialer.Dial(riderURL, nil)
	if err != nil {
		t.Fatalf("dial rider websocket: %v", err)
	}
	defer rider.Close()
	var riderConnected map[string]any
	if err := rider.ReadJSON(&riderConnected); err != nil {
		t.Fatalf("read rider connected: %v", err)
	}

	driverURL := "ws" + strings.TrimPrefix(server.URL, "http") +
		"/ws/driver?id=driver-1&name=Alex&carType=SEDAN&latitude=24.8949&longitude=91.8687"
	driver, _, err := websocket.DefaultDialer.Dial(driverURL, nil)
	if err != nil {
		t.Fatalf("dial driver websocket: %v", err)
	}
	defer driver.Close()
	var registered map[string]any
	if err := driver.ReadJSON(&registered); err != nil {
		t.Fatalf("read registered: %v", err)
	}

	trip := map[string]any{"id": "trip-timeout", "vehicleType": "SEDAN"}
	if err := hub.dispatchTrip("driver-1", trip); err != nil {
		t.Fatalf("dispatchTrip returned error: %v", err)
	}
	var request map[string]any
	if err := driver.ReadJSON(&request); err != nil {
		t.Fatalf("read trip request: %v", err)
	}

	var timeoutMessage map[string]any
	if err := rider.ReadJSON(&timeoutMessage); err != nil {
		t.Fatalf("read timeout message: %v", err)
	}
	if timeoutMessage["answer"] != "TIMEOUT" {
		t.Fatalf("unexpected timeout message: %+v", timeoutMessage)
	}

	var noDriverMessage map[string]any
	if err := rider.ReadJSON(&noDriverMessage); err != nil {
		t.Fatalf("read no-driver message: %v", err)
	}
	if noDriverMessage["status"] != "NO_DRIVERS_AVAILABLE" ||
		noDriverMessage["message"] != "No drivers available" {
		t.Fatalf("unexpected no-driver message: %+v", noDriverMessage)
	}
}

func TestDeclineThenTimeoutOffersNextDriver(t *testing.T) {
	fakeDriver := &fakeDriverClient{available: []*driverv1.Driver{
		{Id: "driver-1", CarType: driverv1.CarType_CAR_TYPE_SEDAN, Available: true},
		{Id: "driver-2", CarType: driverv1.CarType_CAR_TYPE_SEDAN, Available: true},
	}}
	hub := newWebsocketHub(defaultFrontendOrigin, fakeDriver)
	if hub.offerTimeout != 15*time.Second {
		t.Fatalf("offer timeout = %s, want 15s", hub.offerTimeout)
	}
	hub.offerTimeout = 500 * time.Millisecond

	mux := http.NewServeMux()
	mux.HandleFunc("/ws/rider", hub.handleRider)
	mux.HandleFunc("/ws/driver", hub.handleDriver)
	server := httptest.NewServer(mux)
	defer server.Close()

	// Dials and consumes the initial connected/registered message.
	dial := func(path string) *websocket.Conn {
		t.Helper()
		connection, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+path, nil)
		if err != nil {
			t.Fatalf("dial %s: %v", path, err)
		}
		t.Cleanup(func() { connection.Close() })
		_ = connection.SetReadDeadline(time.Now().Add(5 * time.Second))
		var greeting map[string]any
		if err := connection.ReadJSON(&greeting); err != nil {
			t.Fatalf("read greeting from %s: %v", path, err)
		}
		return connection
	}
	expect := func(connection *websocket.Conn, key, want string) {
		t.Helper()
		var message map[string]any
		if err := connection.ReadJSON(&message); err != nil {
			t.Fatalf("read message with %s=%s: %v", key, want, err)
		}
		if message[key] != want {
			t.Fatalf("message = %+v, want %s=%s", message, key, want)
		}
	}

	rider := dial("/ws/rider?id=rider-1")
	otherRider := dial("/ws/rider?id=rider-2")
	first := dial("/ws/driver?id=driver-1&carType=SEDAN")
	second := dial("/ws/driver?id=driver-2&carType=SEDAN")

	trip := map[string]any{"id": "trip-1", "riderId": "rider-1", "vehicleType": "SEDAN"}
	if err := hub.dispatchTrip("driver-1", trip); err != nil {
		t.Fatalf("dispatchTrip returned error: %v", err)
	}
	expect(first, "type", "trip.request")
	if err := first.WriteJSON(map[string]any{"type": "trip.answer", "tripId": "trip-1", "answer": "DECLINE"}); err != nil {
		t.Fatalf("write decline: %v", err)
	}
	expect(first, "type", "trip.answer.result")
	expect(rider, "answer", "DECLINE")

	// The second driver is offered the trip and lets it expire.
	expect(second, "type", "trip.request")
	expect(second, "type", "trip.offer.expired")
	expect(rider, "answer", "TIMEOUT")
	expect(rider, "message", "No drivers available")

	// Both drivers were put back in the pool: 2 connects + 2 re-registrations.
	if len(fakeDriver.registered) != 4 {
		t.Fatalf("registered count = %d, want 4", len(fakeDriver.registered))
	}

	// A late accept is rejected.
	if err := second.WriteJSON(map[string]any{"type": "trip.answer", "tripId": "trip-1", "answer": "ACCEPT"}); err != nil {
		t.Fatalf("write late accept: %v", err)
	}
	expect(second, "reason", "duplicate answer")

	// Another rider hears nothing about this trip.
	_ = otherRider.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	var unexpected map[string]any
	if err := otherRider.ReadJSON(&unexpected); err == nil {
		t.Fatalf("other rider received %+v", unexpected)
	}
}

func TestTripPaidReachesDriverAndReturningRider(t *testing.T) {
	hub := newWebsocketHub(defaultFrontendOrigin, &fakeDriverClient{})
	mux := http.NewServeMux()
	mux.HandleFunc("/ws/rider", hub.handleRider)
	mux.HandleFunc("/ws/driver", hub.handleDriver)
	server := httptest.NewServer(mux)
	defer server.Close()
	baseURL := "ws" + strings.TrimPrefix(server.URL, "http")

	connect := func(path string) *websocket.Conn {
		t.Helper()
		connection, _, err := websocket.DefaultDialer.Dial(baseURL+path, nil)
		if err != nil {
			t.Fatalf("dial %s: %v", path, err)
		}
		_ = connection.SetReadDeadline(time.Now().Add(5 * time.Second))
		var greeting map[string]any
		if err := connection.ReadJSON(&greeting); err != nil {
			t.Fatalf("read greeting: %v", err)
		}
		return connection
	}
	expectPaid := func(connection *websocket.Conn) {
		t.Helper()
		var message map[string]any
		if err := connection.ReadJSON(&message); err != nil {
			t.Fatalf("read paid message: %v", err)
		}
		trip, _ := message["trip"].(map[string]any)
		if message["type"] != "payment.succeeded" || message["tripId"] != "trip-1" || trip["riderId"] != "rider-1" {
			t.Fatalf("message = %+v", message)
		}
	}

	driver := connect("/ws/driver?id=driver-1&carType=SEDAN")
	defer driver.Close()
	hub.mu.Lock()
	hub.acceptedTrips["trip-1"] = "driver-1"
	hub.mu.Unlock()

	// The rider is on Stripe's page, so only the driver is connected.
	hub.notifyTripPaid(map[string]any{"id": "trip-1", "riderId": "rider-1"})
	expectPaid(driver)

	rider := connect("/ws/rider?id=rider-1")
	defer rider.Close()
	expectPaid(rider)
}
