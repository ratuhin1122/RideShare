package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ratuhin1122/RideShare/services/trip/gen/tripv1"
	rabbitmq "github.com/ratuhin1122/RideShare/shared/messaging/rabbitmq"
	"github.com/ratuhin1122/RideShare/shared/tracing"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	defaultListenAddress = ":50051"
	defaultOSRMBaseURL   = "https://router.project-osrm.org"
	statusPaid           = "PAID"
)

type osrmResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Routes  []struct {
		Distance float64 `json:"distance"`
		Duration float64 `json:"duration"`
		Geometry struct {
			Coordinates [][]float64 `json:"coordinates"`
		} `json:"geometry"`
	} `json:"routes"`
}

type tripServer struct {
	tripv1.UnimplementedTripServiceServer
	osrmBaseURL  string
	httpClient   *http.Client
	store        store
	rabbitClient *rabbitmq.Client
}

func newTripServer(osrmBaseURL string, httpClient *http.Client, store store) *tripServer {
	return &tripServer{
		osrmBaseURL: strings.TrimRight(osrmBaseURL, "/"),
		httpClient:  httpClient,
		store:       store,
	}
}

type fareRates struct {
	baseMinorUnits int64
	perKilometer   int64
	perMinute      int64
}

var vehicleFareRates = map[tripv1.VehicleType]fareRates{
	tripv1.VehicleType_VEHICLE_TYPE_SEDAN: {
		baseMinorUnits: 250,
		perKilometer:   120,
		perMinute:      25,
	},
	tripv1.VehicleType_VEHICLE_TYPE_SUV: {
		baseMinorUnits: 400,
		perKilometer:   150,
		perMinute:      35,
	},
	tripv1.VehicleType_VEHICLE_TYPE_VAN: {
		baseMinorUnits: 500,
		perKilometer:   180,
		perMinute:      40,
	},
}

func calculateFare(vehicleType tripv1.VehicleType, distanceMeters int64, durationSeconds int64) (int64, bool) {
	rates, ok := vehicleFareRates[vehicleType]
	if !ok {
		return 0, false
	}

	distanceKilometers := float64(distanceMeters) / 1000
	durationMinutes := float64(durationSeconds) / 60
	total := float64(rates.baseMinorUnits) +
		distanceKilometers*float64(rates.perKilometer) +
		durationMinutes*float64(rates.perMinute)
	return int64(math.Round(total)), true
}

func newFareQuote(distanceMeters int64, durationSeconds int64) (*tripv1.FareQuote, error) {
	vehicleTypes := []tripv1.VehicleType{
		tripv1.VehicleType_VEHICLE_TYPE_SEDAN,
		tripv1.VehicleType_VEHICLE_TYPE_SUV,
		tripv1.VehicleType_VEHICLE_TYPE_VAN,
	}

	fareQuote := &tripv1.FareQuote{
		Fares: make([]*tripv1.FareOption, 0, len(vehicleTypes)),
	}
	for _, vehicleType := range vehicleTypes {
		fareMinorUnits, ok := calculateFare(vehicleType, distanceMeters, durationSeconds)
		if !ok {
			continue
		}
		fareQuote.Fares = append(fareQuote.Fares, &tripv1.FareOption{
			VehicleType:    vehicleType,
			FareMinorUnits: fareMinorUnits,
			CurrencyCode:   "USD",
		})
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, fmt.Errorf("generate fare ID: %w", err)
	}
	fareQuote.Id = fmt.Sprintf("%x", idBytes)
	return fareQuote, nil
}

func (s *tripServer) GetFare(ctx context.Context, req *tripv1.GetFareRequest) (*tripv1.FareQuote, error) {
	if req == nil || strings.TrimSpace(req.Id) == "" {
		return nil, status.Error(codes.InvalidArgument, "fare ID is required")
	}

	quote, err := s.store.GetFareQuote(ctx, req.Id)
	if errors.Is(err, errNotFound) {
		return nil, status.Error(codes.NotFound, "fare not found")
	}
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "load fare: %v", err)
	}
	return quote, nil
}

func parseVehicleType(vehicleType tripv1.VehicleType) (fareRates, bool) {
	rates, ok := vehicleFareRates[vehicleType]
	return rates, ok
}

func (s *tripServer) CreateTrip(ctx context.Context, req *tripv1.CreateTripRequest) (*tripv1.Trip, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "create trip request is required")
	}
	if strings.TrimSpace(req.RiderId) == "" {
		return nil, status.Error(codes.InvalidArgument, "rider ID is required")
	}
	if req.Pickup == nil || req.Destination == nil {
		return nil, status.Error(codes.InvalidArgument, "pickup and destination are required")
	}
	if !validCoordinate(req.Pickup.Latitude, req.Pickup.Longitude) ||
		!validCoordinate(req.Destination.Latitude, req.Destination.Longitude) {
		return nil, status.Error(codes.InvalidArgument, "pickup and destination must contain valid coordinates")
	}
	if _, ok := parseVehicleType(req.VehicleType); !ok {
		return nil, status.Error(codes.InvalidArgument, "a supported vehicle type is required")
	}

	fareQuote, err := s.store.GetFareQuote(ctx, strings.TrimSpace(req.FareId))
	if errors.Is(err, errNotFound) {
		return nil, status.Error(codes.NotFound, "fare quote not found")
	}
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "load fare quote: %v", err)
	}

	fareMinorUnits := int64(0)
	for _, fare := range fareQuote.Fares {
		if fare.VehicleType == req.VehicleType {
			fareMinorUnits = fare.FareMinorUnits
			break
		}
	}
	if fareMinorUnits == 0 {
		return nil, status.Error(codes.InvalidArgument, "selected vehicle fare is unavailable")
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, status.Errorf(codes.Internal, "generate trip ID: %v", err)
	}

	trip := &tripv1.Trip{
		Id:             fmt.Sprintf("%x", idBytes),
		RiderId:        strings.TrimSpace(req.RiderId),
		FareId:         strings.TrimSpace(req.FareId),
		VehicleType:    req.VehicleType,
		Pickup:         &tripv1.GeoPoint{Latitude: req.Pickup.Latitude, Longitude: req.Pickup.Longitude},
		Destination:    &tripv1.GeoPoint{Latitude: req.Destination.Latitude, Longitude: req.Destination.Longitude},
		FareMinorUnits: fareMinorUnits,
		CurrencyCode:   "USD",
		Status:         "CREATED",
	}

	if err := s.store.SaveTrip(ctx, trip); err != nil {
		return nil, status.Errorf(codes.Unavailable, "save trip: %v", err)
	}

	if s.rabbitClient != nil {
		event := map[string]any{
			"event": "trip.created",
			"trip":  tripJSON(trip),
		}
		body, err := json.Marshal(event)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "serialize trip created event: %v", err)
		}
		if err := s.rabbitClient.Publish(ctx, "trip.created", body); err != nil {
			return nil, status.Errorf(codes.Unavailable, "publish trip.created: %v", err)
		}
	}

	return trip, nil
}

func tripJSON(trip *tripv1.Trip) map[string]any {
	return map[string]any{
		"id":             trip.Id,
		"riderId":        trip.RiderId,
		"fareId":         trip.FareId,
		"vehicleType":    fmtVehicleType(trip.VehicleType),
		"fareMinorUnits": trip.FareMinorUnits,
		"currencyCode":   trip.CurrencyCode,
		"status":         trip.Status,
		"pickup":         map[string]float64{"latitude": trip.Pickup.Latitude, "longitude": trip.Pickup.Longitude},
		"destination":    map[string]float64{"latitude": trip.Destination.Latitude, "longitude": trip.Destination.Longitude},
	}
}

// handlePaymentSucceeded marks the trip paid and publishes "trip.paid". An error
// means MongoDB or the publish failed, so the message should be tried again.
func (s *tripServer) handlePaymentSucceeded(ctx context.Context, body []byte, publish func(body []byte) error) error {
	var event struct {
		TripID string `json:"tripId"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("invalid payment.succeeded event: %v", err)
		return nil
	}

	trip, err := s.store.GetTrip(ctx, event.TripID)
	if errors.Is(err, errNotFound) {
		log.Printf("payment.succeeded for unknown trip %q", event.TripID)
		return nil
	}
	if err != nil {
		log.Printf("load trip %q: %v", event.TripID, err)
		return err
	}
	if trip.Status == statusPaid {
		return nil // duplicate event
	}

	// Publish first: if saving fails, the retry only repeats the notification.
	trip.Status = statusPaid
	paidEvent, err := json.Marshal(map[string]any{"event": "trip.paid", "trip": tripJSON(trip)})
	if err != nil {
		return err
	}
	if err := publish(paidEvent); err != nil {
		return err
	}
	if err := s.store.SetTripStatus(ctx, trip.Id, statusPaid); err != nil {
		log.Printf("mark trip %q paid: %v", trip.Id, err)
		return err
	}
	log.Printf("trip %q is paid", trip.Id)
	return nil
}

func (s *tripServer) consumePayments(client *rabbitmq.Client) {
	for _, queue := range []string{"payment.succeeded", "trip.paid"} {
		if _, err := client.DeclareQueue(queue); err != nil {
			log.Printf("declare %s queue: %v", queue, err)
			return
		}
	}
	err := client.Consume("payment.succeeded", func(ctx context.Context, delivery *rabbitmq.Delivery) error {
		return s.handlePaymentSucceeded(ctx, delivery.Delivery.Body, func(body []byte) error {
			return client.Publish(ctx, "trip.paid", body)
		})
	})
	log.Printf("payment.succeeded consumer stopped: %v", err)
}

func (s *tripServer) PreviewTrip(ctx context.Context, req *tripv1.PreviewTripRequest) (*tripv1.PreviewTripResponse, error) {
	if req == nil || req.Pickup == nil || req.Destination == nil {
		return nil, status.Error(codes.InvalidArgument, "pickup and destination are required")
	}
	if !validCoordinate(req.Pickup.Latitude, req.Pickup.Longitude) ||
		!validCoordinate(req.Destination.Latitude, req.Destination.Longitude) {
		return nil, status.Error(codes.InvalidArgument, "pickup and destination must contain valid coordinates")
	}

	routeURL, err := s.routeURL(req.Pickup, req.Destination)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "build OSRM route: %v", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, routeURL, nil)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create OSRM request: %v", err)
	}
	httpReq.Header.Set("Accept", "application/json")

	httpResp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "call OSRM: %v", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return nil, status.Errorf(codes.Unavailable, "OSRM returned HTTP %d", httpResp.StatusCode)
	}

	var osrm osrmResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&osrm); err != nil {
		return nil, status.Errorf(codes.Unavailable, "decode OSRM response: %v", err)
	}
	if osrm.Code != "Ok" {
		message := strings.TrimSpace(osrm.Message)
		if message == "" {
			message = osrm.Code
		}
		return nil, status.Errorf(codes.Unavailable, "OSRM route failed: %s", message)
	}
	if len(osrm.Routes) == 0 {
		return nil, status.Error(codes.Unavailable, "OSRM returned no route")
	}

	route := osrm.Routes[0]
	distanceMeters := int64(math.Round(route.Distance))
	durationSeconds := int64(math.Round(route.Duration))

	fareQuote, err := newFareQuote(distanceMeters, durationSeconds)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create fare quote: %v", err)
	}
	if err := s.store.SaveFareQuote(ctx, fareQuote); err != nil {
		return nil, status.Errorf(codes.Unavailable, "save fare quote: %v", err)
	}

	sedanFareMinorUnits := int64(0)
	for _, fare := range fareQuote.Fares {
		if fare.VehicleType == tripv1.VehicleType_VEHICLE_TYPE_SEDAN {
			sedanFareMinorUnits = fare.FareMinorUnits
			break
		}
	}

	response := &tripv1.PreviewTripResponse{
		DistanceMeters:          distanceMeters,
		DurationSeconds:         durationSeconds,
		EstimatedFareMinorUnits: sedanFareMinorUnits,
		CurrencyCode:            "USD",
		Route:                   make([]*tripv1.GeoPoint, 0, len(route.Geometry.Coordinates)),
		FareId:                  fareQuote.Id,
		Fares:                   fareQuote.Fares,
	}

	for _, coordinate := range route.Geometry.Coordinates {
		if len(coordinate) != 2 {
			continue
		}
		response.Route = append(response.Route, &tripv1.GeoPoint{
			Longitude: coordinate[0],
			Latitude:  coordinate[1],
		})
	}

	return response, nil
}

func (s *tripServer) routeURL(pickup, destination *tripv1.GeoPoint) (string, error) {
	base, err := url.Parse(s.osrmBaseURL)
	if err != nil {
		return "", err
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return "", fmt.Errorf("OSRM base URL must use http or https")
	}

	pickupCoordinate := formatCoordinate(pickup)
	destinationCoordinate := formatCoordinate(destination)
	base.Path = strings.TrimRight(base.Path, "/") +
		"/route/v1/driving/" +
		pickupCoordinate + ";" + destinationCoordinate

	query := base.Query()
	query.Set("overview", "full")
	query.Set("geometries", "geojson")
	base.RawQuery = query.Encode()
	return base.String(), nil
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

func formatCoordinate(point *tripv1.GeoPoint) string {
	return strconv.FormatFloat(point.Longitude, 'f', 6, 64) +
		"," +
		strconv.FormatFloat(point.Latitude, 'f', 6, 64)
}

func fmtVehicleType(vehicleType tripv1.VehicleType) string {
	switch vehicleType {
	case tripv1.VehicleType_VEHICLE_TYPE_SEDAN:
		return "SEDAN"
	case tripv1.VehicleType_VEHICLE_TYPE_SUV:
		return "SUV"
	case tripv1.VehicleType_VEHICLE_TYPE_VAN:
		return "VAN"
	default:
		return "UNSPECIFIED"
	}
}

func main() {
	listenAddress := strings.TrimSpace(os.Getenv("GRPC_LISTEN_ADDRESS"))
	if listenAddress == "" {
		listenAddress = defaultListenAddress
	}

	osrmBaseURL := strings.TrimSpace(os.Getenv("OSRM_BASE_URL"))
	if osrmBaseURL == "" {
		osrmBaseURL = defaultOSRMBaseURL
	}

	rabbitURL := strings.TrimSpace(os.Getenv("RABBITMQ_URL"))
	if rabbitURL == "" {
		rabbitURL = "amqp://rideshare:rideshare-dev-password@rabbitmq:5672/"
	}

	mongoURI := strings.TrimSpace(os.Getenv("MONGODB_URI"))
	if mongoURI == "" {
		mongoURI = "mongodb://rideshare:rideshare-dev-password@mongodb:27017"
	}
	mongoStore, err := newMongoStore(mongoURI, "rideshare")
	if err != nil {
		log.Fatal(err)
	}

	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal(err)
	}

	if err := tracing.Setup(context.Background()); err != nil {
		log.Printf("tracing disabled: %v", err)
	}
	grpcServer := grpc.NewServer(grpc.StatsHandler(otelgrpc.NewServerHandler()))
	server := newTripServer(osrmBaseURL, &http.Client{
		Timeout: 10 * time.Second,
		// OSRM is a public server, so it gets a span but no trace headers.
		Transport: otelhttp.NewTransport(http.DefaultTransport,
			otelhttp.WithPropagators(propagation.NewCompositeTextMapPropagator())),
	}, mongoStore)

	rabbitClient, err := rabbitmq.Dial(rabbitURL)
	if err != nil {
		log.Printf("RabbitMQ unavailable; trip.created events disabled: %v", err)
	} else {
		defer rabbitClient.Close()
		if _, err := rabbitClient.DeclareQueue("trip.created"); err != nil {
			log.Printf("declare trip.created queue: %v", err)
		} else {
			server.rabbitClient = rabbitClient
			go server.consumePayments(rabbitClient)
		}
	}

	tripv1.RegisterTripServiceServer(grpcServer, server)

	log.Printf("trip service listening on %s", listenAddress)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
