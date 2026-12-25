package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ratuhin1122/RideShare/services/driver/gen/driverv1"
	rabbitmq "github.com/ratuhin1122/RideShare/shared/messaging/rabbitmq"
	"github.com/ratuhin1122/RideShare/shared/tracing"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const defaultListenAddress = ":50052"

// gatewayClient passes the trace context to the gateway in HTTP headers.
var gatewayClient = &http.Client{
	Timeout:   5 * time.Second,
	Transport: otelhttp.NewTransport(http.DefaultTransport),
}

type driverServer struct {
	driverv1.UnimplementedDriverServiceServer
	mu      sync.RWMutex
	drivers map[string]*driverv1.Driver
}

type tripCreatedEvent struct {
	Event string `json:"event"`
	Trip  struct {
		ID          string `json:"id"`
		RiderID     string `json:"riderId"`
		FareID      string `json:"fareId"`
		VehicleType string `json:"vehicleType"`
		Status      string `json:"status"`
		Pickup      struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"pickup"`
		Destination struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"destination"`
		FareMinorUnits int64  `json:"fareMinorUnits"`
		CurrencyCode   string `json:"currencyCode"`
	} `json:"trip"`
}

func newDriverServer() *driverServer {
	return &driverServer{
		drivers: make(map[string]*driverv1.Driver),
	}
}

func cloneDriver(driver *driverv1.Driver) *driverv1.Driver {
	if driver == nil {
		return nil
	}
	return &driverv1.Driver{
		Id:        driver.Id,
		Name:      driver.Name,
		CarType:   driver.CarType,
		Latitude:  driver.Latitude,
		Longitude: driver.Longitude,
		Available: driver.Available,
	}
}

func validCarType(carType driverv1.CarType) bool {
	return carType == driverv1.CarType_CAR_TYPE_SEDAN ||
		carType == driverv1.CarType_CAR_TYPE_SUV ||
		carType == driverv1.CarType_CAR_TYPE_VAN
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

func (s *driverServer) RegisterDriver(ctx context.Context, req *driverv1.RegisterDriverRequest) (*driverv1.Driver, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "register request is required")
	}
	if strings.TrimSpace(req.Id) == "" {
		return nil, status.Error(codes.InvalidArgument, "driver ID is required")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, status.Error(codes.InvalidArgument, "driver name is required")
	}
	if !validCarType(req.CarType) {
		return nil, status.Error(codes.InvalidArgument, "a supported car type is required")
	}
	if !validCoordinate(req.Latitude, req.Longitude) {
		return nil, status.Error(codes.InvalidArgument, "a valid location is required")
	}

	driver := &driverv1.Driver{
		Id:        strings.TrimSpace(req.Id),
		Name:      strings.TrimSpace(req.Name),
		CarType:   req.CarType,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Available: true,
	}

	s.mu.Lock()
	s.drivers[driver.Id] = cloneDriver(driver)
	s.mu.Unlock()
	return cloneDriver(driver), nil
}

func (s *driverServer) RemoveDriver(ctx context.Context, req *driverv1.RemoveDriverRequest) (*driverv1.RemoveDriverResponse, error) {
	if req == nil || strings.TrimSpace(req.Id) == "" {
		return nil, status.Error(codes.InvalidArgument, "driver ID is required")
	}

	s.mu.Lock()
	_, existed := s.drivers[strings.TrimSpace(req.Id)]
	if existed {
		delete(s.drivers, strings.TrimSpace(req.Id))
	}
	s.mu.Unlock()
	return &driverv1.RemoveDriverResponse{Removed: existed}, nil
}

func (s *driverServer) FindAvailableDrivers(ctx context.Context, req *driverv1.FindAvailableDriversRequest) (*driverv1.FindAvailableDriversResponse, error) {
	if req == nil || !validCarType(req.CarType) {
		return nil, status.Error(codes.InvalidArgument, "a supported car type is required")
	}

	s.mu.RLock()
	drivers := make([]*driverv1.Driver, 0)
	for _, driver := range s.drivers {
		if driver.Available && driver.CarType == req.CarType {
			drivers = append(drivers, cloneDriver(driver))
		}
	}
	s.mu.RUnlock()

	return &driverv1.FindAvailableDriversResponse{Drivers: drivers}, nil
}

func parseTripVehicleType(value string) (driverv1.CarType, bool) {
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

func (s *driverServer) dispatchTripCreated(ctx context.Context, gatewayURL string, delivery *rabbitmq.Delivery) error {
	var event tripCreatedEvent
	if err := json.Unmarshal(delivery.Delivery.Body, &event); err != nil {
		log.Printf("invalid trip.created event: %v", err)
		return nil
	}
	if event.Event != "trip.created" {
		log.Printf("ignoring RabbitMQ event %q", event.Event)
		return nil
	}

	carType, ok := parseTripVehicleType(event.Trip.VehicleType)
	if !ok {
		log.Printf("trip.created has unsupported vehicle type %q", event.Trip.VehicleType)
		return nil
	}

	response, err := s.FindAvailableDrivers(ctx, &driverv1.FindAvailableDriversRequest{CarType: carType})
	if err != nil {
		return err
	}
	if len(response.Drivers) == 0 {
		log.Printf("no available %s drivers for trip %q", event.Trip.VehicleType, event.Trip.ID)
		statusBody, err := json.Marshal(map[string]any{
			"tripId":  event.Trip.ID,
			"riderId": event.Trip.RiderID,
			"status":  "NO_DRIVERS_AVAILABLE",
			"message": "No drivers available",
		})
		if err == nil {
			statusRequest, err := http.NewRequestWithContext(
				ctx,
				http.MethodPost,
				strings.TrimRight(gatewayURL, "/")+"/internal/trips/status",
				bytes.NewReader(statusBody),
			)
			if err == nil {
				statusRequest.Header.Set("Content-Type", "application/json")
				httpResponse, err := gatewayClient.Do(statusRequest)
				if err == nil {
					httpResponse.Body.Close()
				}
			}
		}
		return nil
	}

	sort.Slice(response.Drivers, func(i, j int) bool {
		return response.Drivers[i].Id < response.Drivers[j].Id
	})
	selected := response.Drivers[0]

	payload := map[string]any{
		"driverId": selected.Id,
		"trip": map[string]any{
			"id":             event.Trip.ID,
			"riderId":        event.Trip.RiderID,
			"fareId":         event.Trip.FareID,
			"vehicleType":    event.Trip.VehicleType,
			"status":         event.Trip.Status,
			"pickup":         map[string]float64{"latitude": event.Trip.Pickup.Latitude, "longitude": event.Trip.Pickup.Longitude},
			"destination":    map[string]float64{"latitude": event.Trip.Destination.Latitude, "longitude": event.Trip.Destination.Longitude},
			"fareMinorUnits": event.Trip.FareMinorUnits,
			"currencyCode":   event.Trip.CurrencyCode,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(gatewayURL, "/")+"/internal/trips/dispatch", bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")

	httpResponse, err := gatewayClient.Do(request)
	if err != nil {
		return err
	}
	defer httpResponse.Body.Close()

	if httpResponse.StatusCode == http.StatusNotFound {
		log.Printf("selected driver %q is not connected to the gateway", selected.Id)
		return nil
	}
	if httpResponse.StatusCode != http.StatusAccepted {
		return fmt.Errorf("gateway dispatch returned HTTP %d", httpResponse.StatusCode)
	}

	_, removeErr := s.RemoveDriver(ctx, &driverv1.RemoveDriverRequest{Id: selected.Id})
	if removeErr != nil {
		log.Printf("remove dispatched driver %q: %v", selected.Id, removeErr)
	}
	log.Printf("dispatched trip %q to driver %q", event.Trip.ID, selected.Id)
	return nil
}

func dialRabbitMQWithRetry(rabbitURL string) (*rabbitmq.Client, error) {
	var client *rabbitmq.Client
	var err error
	for attempt := 1; attempt <= 30; attempt++ {
		client, err = rabbitmq.Dial(rabbitURL)
		if err == nil {
			return client, nil
		}
		log.Printf("RabbitMQ not ready (attempt %d/30): %v", attempt, err)
		time.Sleep(2 * time.Second)
	}
	return nil, err
}

func main() {
	listenAddress := strings.TrimSpace(os.Getenv("GRPC_LISTEN_ADDRESS"))
	if listenAddress == "" {
		listenAddress = defaultListenAddress
	}
	rabbitURL := strings.TrimSpace(os.Getenv("RABBITMQ_URL"))
	if rabbitURL == "" {
		rabbitUser := strings.TrimSpace(os.Getenv("RABBITMQ_USERNAME"))
		rabbitPassword := strings.TrimSpace(os.Getenv("RABBITMQ_PASSWORD"))
		if rabbitUser == "" {
			rabbitUser = "rideshare"
		}
		if rabbitPassword == "" {
			rabbitPassword = "rideshare-dev-password"
		}
		rabbitURL = fmt.Sprintf("amqp://%s:%s@rabbitmq:5672/", rabbitUser, rabbitPassword)
	}
	gatewayURL := strings.TrimSpace(os.Getenv("API_GATEWAY_URL"))
	if gatewayURL == "" {
		gatewayURL = "http://api-gateway:8081"
	}

	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal(err)
	}

	if err := tracing.Setup(context.Background()); err != nil {
		log.Printf("tracing disabled: %v", err)
	}
	grpcServer := grpc.NewServer(grpc.StatsHandler(otelgrpc.NewServerHandler()))
	server := newDriverServer()
	driverv1.RegisterDriverServiceServer(grpcServer, server)

	rabbitClient, err := dialRabbitMQWithRetry(rabbitURL)
	if err != nil {
		log.Printf("RabbitMQ unavailable; trip.created dispatch disabled: %v", err)
	} else {
		defer rabbitClient.Close()
		if _, err := rabbitClient.DeclareQueue("trip.created"); err != nil {
			log.Printf("declare trip.created queue: %v", err)
		} else {
			go func() {
				err := rabbitClient.Consume("trip.created", func(ctx context.Context, delivery *rabbitmq.Delivery) error {
					ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
					defer cancel()
					return server.dispatchTripCreated(ctx, gatewayURL, delivery)
				})
				if err != nil {
					log.Printf("trip.created consumer stopped: %v", err)
				}
			}()
		}
	}

	log.Printf("driver service listening on %s", listenAddress)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
