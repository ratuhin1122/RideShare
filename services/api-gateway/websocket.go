package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ratuhin1122/RideShare/services/driver/gen/driverv1"
	rabbitmq "github.com/ratuhin1122/RideShare/shared/messaging/rabbitmq"
	"google.golang.org/grpc"
)

type driverServiceClient interface {
	RegisterDriver(context.Context, *driverv1.RegisterDriverRequest, ...grpc.CallOption) (*driverv1.Driver, error)
	RemoveDriver(context.Context, *driverv1.RemoveDriverRequest, ...grpc.CallOption) (*driverv1.RemoveDriverResponse, error)
	FindAvailableDrivers(context.Context, *driverv1.FindAvailableDriversRequest, ...grpc.CallOption) (*driverv1.FindAvailableDriversResponse, error)
}

type websocketHub struct {
	upgrader       websocket.Upgrader
	mu             sync.Mutex
	registrationMu sync.Mutex // serializes driver connects and disconnects
	riderIDs       map[*websocket.Conn]string
	driverSockets  map[*websocket.Conn]string
	driverDetails  map[string]*driverv1.Driver
	pendingTrips   map[string]map[string]any
	tripAnswers    map[string]map[string]string
	acceptedTrips  map[string]string
	offerTimers    map[string]*time.Timer
	heldMessages   map[string]map[string]any // "role:id" -> message for a disconnected user
	offerTimeout   time.Duration
	driverClient   driverServiceClient
	frontendOrigin string
	rabbitClient   *rabbitmq.Client
}

type tripDispatchRequest struct {
	DriverID string         `json:"driverId"`
	Trip     map[string]any `json:"trip"`
}

func (hub *websocketHub) dispatchTrip(driverID string, trip map[string]any) error {
	hub.mu.Lock()
	tripID, _ := trip["id"].(string)
	if tripID != "" {
		hub.pendingTrips[tripID] = cloneMap(trip)
		if existingTimer := hub.offerTimers[tripID]; existingTimer != nil {
			existingTimer.Stop()
		}
	}

	for connection, registeredDriverID := range hub.driverSockets {
		if registeredDriverID == driverID {
			if err := connection.WriteJSON(map[string]any{
				"type":     "trip.request",
				"driverId": driverID,
				"trip":     trip,
			}); err != nil {
				hub.mu.Unlock()
				return err
			}
			if tripID != "" {
				hub.offerTimers[tripID] = time.AfterFunc(hub.offerTimeout, func() {
					hub.handleOfferTimeout(tripID, driverID)
				})
			}
			hub.mu.Unlock()
			return nil
		}
	}
	hub.mu.Unlock()
	return &websocketProtocolError{message: "matching driver is not connected"}
}

func cloneMap(input map[string]any) map[string]any {
	output := make(map[string]any, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}

func newWebsocketHub(frontendOrigin string, driverClient driverServiceClient) *websocketHub {
	hub := &websocketHub{
		riderIDs:       make(map[*websocket.Conn]string),
		driverSockets:  make(map[*websocket.Conn]string),
		driverDetails:  make(map[string]*driverv1.Driver),
		pendingTrips:   make(map[string]map[string]any),
		tripAnswers:    make(map[string]map[string]string),
		acceptedTrips:  make(map[string]string),
		offerTimers:    make(map[string]*time.Timer),
		heldMessages:   make(map[string]map[string]any),
		offerTimeout:   15 * time.Second,
		driverClient:   driverClient,
		frontendOrigin: frontendOrigin,
	}
	hub.upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin == "" || isAllowedFrontendOrigin(hub.frontendOrigin, origin)
		},
	}
	return hub
}

func (hub *websocketHub) handleRider(w http.ResponseWriter, r *http.Request) {
	connection, err := hub.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade rider websocket: %v", err)
		return
	}

	riderID := strings.TrimSpace(r.URL.Query().Get("id"))
	hub.mu.Lock()
	hub.riderIDs[connection] = riderID
	hub.mu.Unlock()
	defer func() {
		hub.mu.Lock()
		delete(hub.riderIDs, connection)
		hub.mu.Unlock()
		connection.Close()
	}()

	hub.writeJSON(connection, map[string]any{"type": "connected", "role": "rider"})
	hub.sendHeldMessage(connection, "rider:"+riderID)
	connection.SetReadLimit(64 * 1024)

	for {
		if _, _, err := connection.ReadMessage(); err != nil {
			return
		}
	}
}

func (hub *websocketHub) handleDriver(w http.ResponseWriter, r *http.Request) {
	if hub.driverClient == nil {
		http.Error(w, "driver service is not configured", http.StatusServiceUnavailable)
		return
	}

	connection, err := hub.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade driver websocket: %v", err)
		return
	}

	hub.registrationMu.Lock()
	driver, err := hub.registerDriver(r)
	if err != nil {
		hub.registrationMu.Unlock()
		log.Printf("register driver websocket: %v", err)
		connection.WriteJSON(map[string]string{"type": "error", "message": err.Error()})
		connection.Close()
		return
	}

	hub.mu.Lock()
	hub.driverSockets[connection] = driver.Id
	hub.driverDetails[driver.Id] = driverJSONDriver(driver)
	hub.mu.Unlock()
	hub.registrationMu.Unlock()

	defer func() {
		defer connection.Close()
		hub.registrationMu.Lock()
		defer hub.registrationMu.Unlock()

		hub.mu.Lock()
		delete(hub.driverSockets, connection)
		// After a reload or reconnect, the same driver may already have a newer
		// connection. Then the driver must stay registered.
		for _, connectedDriverID := range hub.driverSockets {
			if connectedDriverID == driver.Id {
				hub.mu.Unlock()
				return
			}
		}
		delete(hub.driverDetails, driver.Id)
		hub.mu.Unlock()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, removeErr := hub.driverClient.RemoveDriver(ctx, &driverv1.RemoveDriverRequest{Id: driver.Id})
		if removeErr != nil {
			log.Printf("remove disconnected driver %q: %v", driver.Id, removeErr)
		}
	}()

	hub.writeJSON(connection, map[string]any{"type": "registered", "driver": driverJSON(driver)})
	hub.sendHeldMessage(connection, "driver:"+driver.Id)
	connection.SetReadLimit(64 * 1024)

	for {
		_, payload, err := connection.ReadMessage()
		if err != nil {
			return
		}
		var message map[string]any
		if err := json.Unmarshal(payload, &message); err != nil {
			hub.writeJSON(connection, map[string]any{
				"type":     "trip.answer.result",
				"accepted": false,
				"reason":   "invalid answer payload",
			})
			continue
		}
		if message["type"] == "trip.answer" {
			hub.handleTripAnswer(connection, driver.Id, message)
		}
	}
}

func driverJSONDriver(driver *driverv1.Driver) *driverv1.Driver {
	return &driverv1.Driver{
		Id:        driver.Id,
		Name:      driver.Name,
		CarType:   driver.CarType,
		Latitude:  driver.Latitude,
		Longitude: driver.Longitude,
		Available: driver.Available,
	}
}

func (hub *websocketHub) handleTripAnswer(
	connection *websocket.Conn,
	driverID string,
	message map[string]any,
) {
	tripID, _ := message["tripId"].(string)
	answer, _ := message["answer"].(string)
	answer = strings.ToUpper(strings.TrimSpace(answer))
	tripID = strings.TrimSpace(tripID)
	if tripID == "" || (answer != "ACCEPT" && answer != "DECLINE") {
		hub.writeJSON(connection, map[string]any{
			"type":     "trip.answer.result",
			"accepted": false,
			"reason":   "answer must be ACCEPT or DECLINE",
		})
		return
	}

	hub.mu.Lock()
	if _, alreadyAccepted := hub.acceptedTrips[tripID]; alreadyAccepted {
		hub.mu.Unlock()
		hub.writeJSON(connection, map[string]any{
			"type":     "trip.answer.result",
			"tripId":   tripID,
			"accepted": false,
			"reason":   "trip already answered",
		})
		return
	}
	if hub.tripAnswers[tripID] == nil {
		hub.tripAnswers[tripID] = make(map[string]string)
	}
	if _, alreadyAnswered := hub.tripAnswers[tripID][driverID]; alreadyAnswered {
		hub.mu.Unlock()
		hub.writeJSON(connection, map[string]any{
			"type":     "trip.answer.result",
			"tripId":   tripID,
			"accepted": false,
			"reason":   "duplicate answer",
		})
		return
	}
	hub.tripAnswers[tripID][driverID] = answer
	if answer == "ACCEPT" {
		hub.acceptedTrips[tripID] = driverID
	}
	pendingTrip := cloneMap(hub.pendingTrips[tripID])
	if timer := hub.offerTimers[tripID]; timer != nil {
		timer.Stop()
		delete(hub.offerTimers, tripID)
	}
	hub.mu.Unlock()

	hub.writeJSON(connection, map[string]any{
		"type":     "trip.answer.result",
		"tripId":   tripID,
		"accepted": true,
		"answer":   answer,
		"driverId": driverID,
	})

	hub.sendToRider(tripRiderID(pendingTrip), map[string]any{
		"type":     "trip.answer",
		"tripId":   tripID,
		"answer":   answer,
		"driverId": driverID,
	})

	if answer == "DECLINE" {
		hub.redeliverTrip(tripID, driverID, pendingTrip)
	} else if answer == "ACCEPT" && pendingTrip != nil && hub.rabbitClient != nil {
		event := map[string]any{
			"event": "trip.accepted",
			"trip":  pendingTrip,
			"driver": map[string]any{
				"id": driverID,
			},
		}
		body, err := json.Marshal(event)
		if err != nil {
			log.Printf("serialize trip.accepted: %v", err)
		} else if err := hub.rabbitClient.Publish(context.Background(), "trip.accepted", body); err != nil {
			log.Printf("publish trip.accepted: %v", err)
		}
	}
}

// writeJSON holds the hub lock because a WebSocket connection allows only one
// writer at a time, and offer timers write from their own goroutines.
func (hub *websocketHub) writeJSON(connection *websocket.Conn, message map[string]any) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	_ = connection.WriteJSON(message)
}

func (hub *websocketHub) sendToRider(riderID string, message map[string]any) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	for connection, registeredRiderID := range hub.riderIDs {
		if registeredRiderID == riderID {
			_ = connection.WriteJSON(message)
		}
	}
}

func (hub *websocketHub) consumeTripPaid() {
	err := hub.rabbitClient.Consume("trip.paid", func(_ context.Context, delivery *rabbitmq.Delivery) error {
		var event struct {
			Trip map[string]any `json:"trip"`
		}
		if err := json.Unmarshal(delivery.Delivery.Body, &event); err != nil {
			log.Printf("invalid trip.paid event: %v", err)
			return nil
		}
		hub.notifyTripPaid(event.Trip)
		return nil
	})
	log.Printf("trip.paid consumer stopped: %v", err)
}

// notifyTripPaid tells the rider and the driver who accepted the trip.
func (hub *websocketHub) notifyTripPaid(trip map[string]any) {
	tripID, _ := trip["id"].(string)
	message := map[string]any{"type": "payment.succeeded", "tripId": tripID, "trip": trip}

	hub.mu.Lock()
	defer hub.mu.Unlock()
	hub.sendOrHold(hub.riderIDs, "rider", tripRiderID(trip), message)
	if driverID := hub.acceptedTrips[tripID]; driverID != "" {
		hub.sendOrHold(hub.driverSockets, "driver", driverID, message)
	} else {
		log.Printf("trip.paid: no known driver for trip %q", tripID)
	}
}

// sendOrHold keeps the message when the user is not connected. That is normal
// for a rider, whose tab is on Stripe's page while paying. The caller must hold
// the hub lock.
func (hub *websocketHub) sendOrHold(sockets map[*websocket.Conn]string, role, userID string, message map[string]any) {
	sent := false
	for connection, connectedID := range sockets {
		if connectedID == userID && connection.WriteJSON(message) == nil {
			sent = true
		}
	}
	if !sent {
		hub.heldMessages[role+":"+userID] = message
	}
}

func (hub *websocketHub) sendHeldMessage(connection *websocket.Conn, key string) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if message, held := hub.heldMessages[key]; held && connection.WriteJSON(message) == nil {
		delete(hub.heldMessages, key)
	}
}

func (hub *websocketHub) sendNoDrivers(riderID, tripID string) {
	hub.sendToRider(riderID, map[string]any{
		"type":    "trip.status",
		"tripId":  tripID,
		"status":  "NO_DRIVERS_AVAILABLE",
		"message": "No drivers available",
	})
}

func tripRiderID(trip map[string]any) string {
	riderID, _ := trip["riderId"].(string)
	return riderID
}

func (hub *websocketHub) sendPaymentCheckout(
	riderID,
	tripID,
	checkoutURL,
	currencyCode string,
	fareMinorUnits int64,
) error {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	for connection, registeredRiderID := range hub.riderIDs {
		if registeredRiderID == riderID {
			return connection.WriteJSON(map[string]any{
				"type":           "payment.checkout",
				"tripId":         tripID,
				"checkoutUrl":    checkoutURL,
				"status":         "CHECKOUT_READY",
				"fareMinorUnits": fareMinorUnits,
				"currencyCode":   currencyCode,
			})
		}
	}
	return &websocketProtocolError{message: "rider is not connected"}
}

func (hub *websocketHub) handleOfferTimeout(tripID, timedOutDriverID string) {
	hub.mu.Lock()
	if _, accepted := hub.acceptedTrips[tripID]; accepted {
		hub.mu.Unlock()
		return
	}
	if _, alreadyAnswered := hub.tripAnswers[tripID][timedOutDriverID]; alreadyAnswered {
		hub.mu.Unlock()
		return
	}
	if hub.tripAnswers[tripID] == nil {
		hub.tripAnswers[tripID] = make(map[string]string)
	}
	hub.tripAnswers[tripID][timedOutDriverID] = "TIMEOUT"
	pendingTrip := cloneMap(hub.pendingTrips[tripID])
	delete(hub.offerTimers, tripID)
	// Tell the driver the offer is gone so their dialog closes.
	for connection, driverID := range hub.driverSockets {
		if driverID == timedOutDriverID {
			_ = connection.WriteJSON(map[string]any{
				"type":   "trip.offer.expired",
				"tripId": tripID,
			})
		}
	}
	hub.mu.Unlock()

	hub.sendToRider(tripRiderID(pendingTrip), map[string]any{
		"type":     "trip.answer",
		"tripId":   tripID,
		"answer":   "TIMEOUT",
		"driverId": timedOutDriverID,
	})
	hub.redeliverTrip(tripID, timedOutDriverID, pendingTrip)
}

// makeDriverAvailable registers a still-connected driver again. Drivers are
// removed from the driver service while they hold an offer.
func (hub *websocketHub) makeDriverAvailable(ctx context.Context, driverID string) {
	hub.mu.Lock()
	driver := hub.driverDetails[driverID]
	hub.mu.Unlock()
	if driver == nil {
		return
	}
	if _, err := hub.driverClient.RegisterDriver(ctx, &driverv1.RegisterDriverRequest{
		Id:        driver.Id,
		Name:      driver.Name,
		CarType:   driver.CarType,
		Latitude:  driver.Latitude,
		Longitude: driver.Longitude,
	}); err != nil {
		log.Printf("make driver %q available: %v", driverID, err)
	}
}

func (hub *websocketHub) redeliverTrip(tripID string, declinedDriverID string, trip map[string]any) {
	if hub.driverClient == nil || trip == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	hub.makeDriverAvailable(ctx, declinedDriverID)

	vehicleType, ok := parseTripVehicleTypeForDispatch(trip)
	if !ok {
		hub.sendNoDrivers(tripRiderID(trip), tripID)
		return
	}

	response, err := hub.driverClient.FindAvailableDrivers(ctx, &driverv1.FindAvailableDriversRequest{
		CarType: vehicleType,
	})
	if err != nil {
		log.Printf("find redelivery drivers: %v", err)
		hub.sendNoDrivers(tripRiderID(trip), tripID)
		return
	}

	hub.mu.Lock()
	answered := hub.tripAnswers[tripID]
	hub.mu.Unlock()

	for _, driver := range response.Drivers {
		if driver.Id == declinedDriverID {
			continue
		}
		if _, alreadyAnswered := answered[driver.Id]; alreadyAnswered {
			continue
		}
		if err := hub.dispatchTrip(driver.Id, trip); err != nil {
			continue
		}
		_, _ = hub.driverClient.RemoveDriver(ctx, &driverv1.RemoveDriverRequest{Id: driver.Id})
		return
	}

	hub.sendNoDrivers(tripRiderID(trip), tripID)
}

func parseTripVehicleTypeForDispatch(trip map[string]any) (driverv1.CarType, bool) {
	value, _ := trip["vehicleType"].(string)
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "SEDAN":
		return driverv1.CarType_CAR_TYPE_SEDAN, true
	case "SUV":
		return driverv1.CarType_CAR_TYPE_SUV, true
	case "VAN":
		return driverv1.CarType_CAR_TYPE_VAN, true
	default:
		return driverv1.CarType_CAR_TYPE_UNSPECIFIED, false
	}
}

func (hub *websocketHub) registerDriver(r *http.Request) (*driverv1.Driver, error) {
	query := r.URL.Query()
	id := strings.TrimSpace(query.Get("id"))
	if id == "" {
		idBytes := make([]byte, 16)
		if _, err := rand.Read(idBytes); err != nil {
			return nil, err
		}
		id = hex.EncodeToString(idBytes)
	}

	name := strings.TrimSpace(query.Get("name"))
	if name == "" {
		name = "Driver"
	}

	carType, err := parseCarType(query.Get("carType"))
	if err != nil {
		return nil, err
	}

	latitude, err := parseCoordinate(query.Get("latitude"), 24.8949)
	if err != nil {
		return nil, err
	}
	longitude, err := parseCoordinate(query.Get("longitude"), 91.8687)
	if err != nil {
		return nil, err
	}
	if !validCoordinate(latitude, longitude) {
		return nil, &websocketProtocolError{message: "invalid driver coordinates"}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return hub.driverClient.RegisterDriver(ctx, &driverv1.RegisterDriverRequest{
		Id:        id,
		Name:      name,
		CarType:   carType,
		Latitude:  latitude,
		Longitude: longitude,
	})
}

type websocketProtocolError struct {
	message string
}

func (e *websocketProtocolError) Error() string {
	return e.message
}

func parseCarType(value string) (driverv1.CarType, error) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "", "SEDAN":
		return driverv1.CarType_CAR_TYPE_SEDAN, nil
	case "SUV":
		return driverv1.CarType_CAR_TYPE_SUV, nil
	case "VAN":
		return driverv1.CarType_CAR_TYPE_VAN, nil
	default:
		return driverv1.CarType_CAR_TYPE_UNSPECIFIED, &websocketProtocolError{
			message: "carType must be SEDAN, SUV, or VAN",
		}
	}
}

func parseCoordinate(value string, fallback float64) (float64, error) {
	if strings.TrimSpace(value) == "" {
		return fallback, nil
	}
	coordinate, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, &websocketProtocolError{message: "invalid driver coordinates"}
	}
	return coordinate, nil
}

func validCoordinate(latitude, longitude float64) bool {
	return !math.IsNaN(latitude) &&
		!math.IsInf(latitude, 0) &&
		!math.IsNaN(longitude) &&
		!math.IsInf(longitude, 0) &&
		latitude >= -90 &&
		latitude <= 90 &&
		longitude >= -180 &&
		longitude <= 180
}

func driverJSON(driver *driverv1.Driver) map[string]any {
	return map[string]any{
		"id":        driver.Id,
		"name":      driver.Name,
		"carType":   fmtCarType(driver.CarType),
		"latitude":  driver.Latitude,
		"longitude": driver.Longitude,
		"available": driver.Available,
	}
}

func fmtCarType(carType driverv1.CarType) string {
	switch carType {
	case driverv1.CarType_CAR_TYPE_SEDAN:
		return "SEDAN"
	case driverv1.CarType_CAR_TYPE_SUV:
		return "SUV"
	case driverv1.CarType_CAR_TYPE_VAN:
		return "VAN"
	default:
		return "UNSPECIFIED"
	}
}
