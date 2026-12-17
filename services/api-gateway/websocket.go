package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ratuhin1122/RideShare/services/driver/gen/driverv1"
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
	riderSockets   map[*websocket.Conn]struct{}
	driverSockets  map[*websocket.Conn]string
	driverClient   driverServiceClient
	frontendOrigin string
}

type tripDispatchRequest struct {
	DriverID string         `json:"driverId"`
	Trip     map[string]any `json:"trip"`
}

func (hub *websocketHub) dispatchTrip(driverID string, trip map[string]any) error {
	hub.mu.Lock()
	defer hub.mu.Unlock()

	for connection, registeredDriverID := range hub.driverSockets {
		if registeredDriverID == driverID {
			if err := connection.WriteJSON(map[string]any{
				"type": "trip.request",
				"trip": trip,
			}); err != nil {
				return err
			}
			return nil
		}
	}
	return &websocketProtocolError{message: "matching driver is not connected"}
}

func newWebsocketHub(frontendOrigin string, driverClient driverServiceClient) *websocketHub {
	hub := &websocketHub{
		riderSockets:   make(map[*websocket.Conn]struct{}),
		driverSockets:  make(map[*websocket.Conn]string),
		driverClient:   driverClient,
		frontendOrigin: frontendOrigin,
	}
	hub.upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin == "" || origin == hub.frontendOrigin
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

	hub.mu.Lock()
	hub.riderSockets[connection] = struct{}{}
	hub.mu.Unlock()
	defer func() {
		hub.mu.Lock()
		delete(hub.riderSockets, connection)
		hub.mu.Unlock()
		connection.Close()
	}()

	_ = connection.WriteJSON(map[string]string{"type": "connected", "role": "rider"})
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

	driver, err := hub.registerDriver(r)
	if err != nil {
		log.Printf("register driver websocket: %v", err)
		connection.WriteJSON(map[string]string{"type": "error", "message": err.Error()})
		connection.Close()
		return
	}

	hub.mu.Lock()
	hub.driverSockets[connection] = driver.Id
	hub.mu.Unlock()

	defer func() {
		hub.mu.Lock()
		delete(hub.driverSockets, connection)
		hub.mu.Unlock()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, removeErr := hub.driverClient.RemoveDriver(ctx, &driverv1.RemoveDriverRequest{Id: driver.Id})
		if removeErr != nil {
			log.Printf("remove disconnected driver %q: %v", driver.Id, removeErr)
		}
		connection.Close()
	}()

	_ = connection.WriteJSON(map[string]any{"type": "registered", "driver": driverJSON(driver)})
	connection.SetReadLimit(64 * 1024)

	for {
		if _, _, err := connection.ReadMessage(); err != nil {
			return
		}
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
