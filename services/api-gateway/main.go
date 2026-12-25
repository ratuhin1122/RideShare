package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ratuhin1122/RideShare/services/driver/gen/driverv1"
	"github.com/ratuhin1122/RideShare/services/trip/gen/tripv1"
	rabbitmq "github.com/ratuhin1122/RideShare/shared/messaging/rabbitmq"
	"github.com/ratuhin1122/RideShare/shared/tracing"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultFrontendOrigin = "http://localhost:3000"
	defaultDriverAddress  = "driver:50052"
	defaultTripAddress    = "trip:50051"
	listenAddress         = ":8081"
)

type previewTripRequest struct {
	Pickup      *inputGeoPoint `json:"pickup"`
	Destination *inputGeoPoint `json:"destination"`
}

type geoPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type inputGeoPoint struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type fareOption struct {
	VehicleType    string `json:"vehicleType"`
	FareMinorUnits int64  `json:"fareMinorUnits"`
	CurrencyCode   string `json:"currencyCode"`
}

type previewTripResponse struct {
	DistanceMeters          int64        `json:"distanceMeters"`
	DurationSeconds         int64        `json:"durationSeconds"`
	EstimatedFareMinorUnits int64        `json:"estimatedFareMinorUnits"`
	CurrencyCode            string       `json:"currencyCode"`
	Route                   []geoPoint   `json:"route"`
	FareID                  string       `json:"fareId"`
	Fares                   []fareOption `json:"fares"`
}

type createTripRequest struct {
	RiderID     string         `json:"riderId"`
	FareID      string         `json:"fareId"`
	VehicleType string         `json:"vehicleType"`
	Pickup      *inputGeoPoint `json:"pickup"`
	Destination *inputGeoPoint `json:"destination"`
}

type createdTripResponse struct {
	ID             string   `json:"id"`
	RiderID        string   `json:"riderId"`
	FareID         string   `json:"fareId"`
	VehicleType    string   `json:"vehicleType"`
	Pickup         geoPoint `json:"pickup"`
	Destination    geoPoint `json:"destination"`
	FareMinorUnits int64    `json:"fareMinorUnits"`
	CurrencyCode   string   `json:"currencyCode"`
	Status         string   `json:"status"`
}

type tripPreviewClient interface {
	PreviewTrip(context.Context, *tripv1.PreviewTripRequest, ...grpc.CallOption) (*tripv1.PreviewTripResponse, error)
	CreateTrip(context.Context, *tripv1.CreateTripRequest, ...grpc.CallOption) (*tripv1.Trip, error)
}

func main() {
	frontendOrigin := strings.TrimSpace(os.Getenv("FRONTEND_ORIGIN"))
	if frontendOrigin == "" {
		frontendOrigin = defaultFrontendOrigin
	}
	tripAddress := strings.TrimSpace(os.Getenv("TRIP_GRPC_ADDRESS"))
	if tripAddress == "" {
		tripAddress = defaultTripAddress
	}
	driverAddress := strings.TrimSpace(os.Getenv("DRIVER_GRPC_ADDRESS"))
	if driverAddress == "" {
		driverAddress = defaultDriverAddress
	}

	if err := tracing.Setup(context.Background()); err != nil {
		log.Printf("tracing disabled: %v", err)
	}

	tripConnection, err := grpc.NewClient(
		tripAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		log.Fatalf("create trip gRPC client: %v", err)
	}
	defer tripConnection.Close()

	driverConnection, err := grpc.NewClient(
		driverAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		log.Fatalf("create driver gRPC client: %v", err)
	}
	defer driverConnection.Close()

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
		rabbitURL = "amqp://" + rabbitUser + ":" + rabbitPassword + "@rabbitmq:5672/"
	}
	rabbitClient, err := rabbitmq.Dial(rabbitURL)
	if err != nil {
		log.Printf("RabbitMQ unavailable; event publishing disabled: %v", err)
		rabbitClient = nil
	} else {
		defer rabbitClient.Close()
		for _, queue := range []string{"trip.accepted", paymentSucceededQueue, "trip.paid"} {
			if _, err := rabbitClient.DeclareQueue(queue); err != nil {
				log.Printf("declare %s queue: %v", queue, err)
				rabbitClient = nil
				break
			}
		}
	}

	server := &http.Server{
		Addr: listenAddress,
		Handler: traceHTTP(newHandlerWithServicesAndRabbit(
			frontendOrigin,
			tripv1.NewTripServiceClient(tripConnection),
			driverv1.NewDriverServiceClient(driverConnection),
			rabbitClient,
			strings.TrimSpace(os.Getenv("STRIPE_WEBHOOK_SECRET")),
		)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("api-gateway listening on %s", listenAddress)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func newHandler(frontendOrigin string) http.Handler {
	return newHandlerWithTrip(frontendOrigin, nil)
}

func newHandlerWithTrip(frontendOrigin string, tripClient tripPreviewClient) http.Handler {
	return newHandlerWithServices(frontendOrigin, tripClient, nil)
}

func newHandlerWithServices(frontendOrigin string, tripClient tripPreviewClient, driverClient driverServiceClient) http.Handler {
	return newHandlerWithServicesAndRabbit(frontendOrigin, tripClient, driverClient, nil, "")
}

func newHandlerWithServicesAndRabbit(
	frontendOrigin string,
	tripClient tripPreviewClient,
	driverClient driverServiceClient,
	rabbitClient *rabbitmq.Client,
	stripeWebhookSecret string,
) http.Handler {
	mux := http.NewServeMux()
	websocketHub := newWebsocketHub(frontendOrigin, driverClient)
	websocketHub.rabbitClient = rabbitClient
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET, OPTIONS")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte("{\"status\":\"ok\"}\n")); err != nil {
			log.Printf("write health response: %v", err)
		}
	})

	mux.HandleFunc("/trip/preview", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST, OPTIONS")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if tripClient == nil {
			http.Error(w, "trip service is not configured", http.StatusServiceUnavailable)
			return
		}

		defer r.Body.Close()
		var request previewTripRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			http.Error(w, "invalid JSON request", http.StatusBadRequest)
			return
		}
		if request.Pickup == nil || request.Destination == nil {
			http.Error(w, "pickup and destination are required", http.StatusBadRequest)
			return
		}
		if !validHTTPCoordinate(request.Pickup) || !validHTTPCoordinate(request.Destination) {
			http.Error(w, "pickup and destination must contain valid coordinates", http.StatusBadRequest)
			return
		}

		grpcResponse, err := tripClient.PreviewTrip(r.Context(), &tripv1.PreviewTripRequest{
			Pickup: &tripv1.GeoPoint{
				Latitude:  *request.Pickup.Latitude,
				Longitude: *request.Pickup.Longitude,
			},
			Destination: &tripv1.GeoPoint{
				Latitude:  *request.Destination.Latitude,
				Longitude: *request.Destination.Longitude,
			},
		})
		if err != nil {
			log.Printf("preview trip: %v", err)
			http.Error(w, "trip preview failed", http.StatusBadGateway)
			return
		}

		response := previewTripResponse{
			DistanceMeters:          grpcResponse.DistanceMeters,
			DurationSeconds:         grpcResponse.DurationSeconds,
			EstimatedFareMinorUnits: grpcResponse.EstimatedFareMinorUnits,
			CurrencyCode:            grpcResponse.CurrencyCode,
			Route:                   make([]geoPoint, 0, len(grpcResponse.Route)),
			FareID:                  grpcResponse.FareId,
			Fares:                   make([]fareOption, 0, len(grpcResponse.Fares)),
		}
		for _, point := range grpcResponse.Route {
			response.Route = append(response.Route, geoPoint{
				Latitude:  point.Latitude,
				Longitude: point.Longitude,
			})
		}
		for _, fare := range grpcResponse.Fares {
			response.Fares = append(response.Fares, fareOption{
				VehicleType:    fmtVehicleType(fare.VehicleType),
				FareMinorUnits: fare.FareMinorUnits,
				CurrencyCode:   fare.CurrencyCode,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("write trip preview response: %v", err)
		}
	})

	mux.HandleFunc("/trip/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST, OPTIONS")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if tripClient == nil {
			http.Error(w, "trip service is not configured", http.StatusServiceUnavailable)
			return
		}

		defer r.Body.Close()
		var request createTripRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			http.Error(w, "invalid JSON request", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(request.RiderID) == "" ||
			strings.TrimSpace(request.FareID) == "" ||
			request.Pickup == nil ||
			request.Destination == nil {
			http.Error(w, "riderId, fareId, pickup and destination are required", http.StatusBadRequest)
			return
		}
		if !validHTTPCoordinate(request.Pickup) || !validHTTPCoordinate(request.Destination) {
			http.Error(w, "pickup and destination must contain valid coordinates", http.StatusBadRequest)
			return
		}

		vehicleType, err := parseVehicleType(request.VehicleType)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		grpcResponse, err := tripClient.CreateTrip(r.Context(), &tripv1.CreateTripRequest{
			RiderId:     request.RiderID,
			FareId:      request.FareID,
			VehicleType: vehicleType,
			Pickup: &tripv1.GeoPoint{
				Latitude:  *request.Pickup.Latitude,
				Longitude: *request.Pickup.Longitude,
			},
			Destination: &tripv1.GeoPoint{
				Latitude:  *request.Destination.Latitude,
				Longitude: *request.Destination.Longitude,
			},
		})
		if err != nil {
			log.Printf("create trip: %v", err)
			http.Error(w, "trip creation failed", http.StatusBadGateway)
			return
		}

		response := createdTripResponse{
			ID:             grpcResponse.Id,
			RiderID:        grpcResponse.RiderId,
			FareID:         grpcResponse.FareId,
			VehicleType:    fmtVehicleType(grpcResponse.VehicleType),
			Pickup:         geoPoint{Latitude: grpcResponse.Pickup.Latitude, Longitude: grpcResponse.Pickup.Longitude},
			Destination:    geoPoint{Latitude: grpcResponse.Destination.Latitude, Longitude: grpcResponse.Destination.Longitude},
			FareMinorUnits: grpcResponse.FareMinorUnits,
			CurrencyCode:   grpcResponse.CurrencyCode,
			Status:         grpcResponse.Status,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("write created trip response: %v", err)
		}
	})

	mux.HandleFunc("/internal/trips/dispatch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		defer r.Body.Close()
		var request tripDispatchRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			http.Error(w, "invalid JSON request", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(request.DriverID) == "" || request.Trip == nil {
			http.Error(w, "driverId and trip are required", http.StatusBadRequest)
			return
		}

		if err := websocketHub.dispatchTrip(request.DriverID, request.Trip); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		if err := json.NewEncoder(w).Encode(map[string]any{
			"dispatched": true,
			"driverId":   request.DriverID,
		}); err != nil {
			log.Printf("write trip dispatch response: %v", err)
		}
	})

	mux.HandleFunc("/internal/trips/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		defer r.Body.Close()
		var statusRequest struct {
			TripID  string `json:"tripId"`
			RiderID string `json:"riderId"`
			Status  string `json:"status"`
			Message string `json:"message"`
		}
		if err := json.NewDecoder(r.Body).Decode(&statusRequest); err != nil {
			http.Error(w, "invalid JSON request", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(statusRequest.TripID) == "" {
			http.Error(w, "tripId is required", http.StatusBadRequest)
			return
		}

		message := strings.TrimSpace(statusRequest.Message)
		if message == "" {
			message = "No drivers available"
		}
		websocketHub.sendToRider(statusRequest.RiderID, map[string]any{
			"type":    "trip.status",
			"tripId":  statusRequest.TripID,
			"status":  "NO_DRIVERS_AVAILABLE",
			"message": message,
		})

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{"broadcast": true})
	})

	mux.HandleFunc("/internal/payments/checkout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		defer r.Body.Close()
		var request struct {
			RiderID        string `json:"riderId"`
			TripID         string `json:"tripId"`
			CheckoutURL    string `json:"checkoutUrl"`
			FareMinorUnits int64  `json:"fareMinorUnits"`
			CurrencyCode   string `json:"currencyCode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "invalid JSON request", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(request.RiderID) == "" ||
			strings.TrimSpace(request.TripID) == "" ||
			strings.TrimSpace(request.CheckoutURL) == "" {
			http.Error(w, "riderId, tripId and checkoutUrl are required", http.StatusBadRequest)
			return
		}

		if err := websocketHub.sendPaymentCheckout(
			request.RiderID,
			request.TripID,
			request.CheckoutURL,
			request.CurrencyCode,
			request.FareMinorUnits,
		); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{"sent": true})
	})

	var publishPayment func(context.Context, []byte) error
	if rabbitClient != nil {
		publishPayment = func(ctx context.Context, body []byte) error {
			return rabbitClient.Publish(ctx, paymentSucceededQueue, body)
		}
	}
	if rabbitClient != nil {
		go websocketHub.consumeTripPaid()
	}
	mux.Handle("/webhook/stripe", newStripeWebhook(stripeWebhookSecret, publishPayment))

	mux.HandleFunc("/ws/rider", websocketHub.handleRider)
	mux.HandleFunc("/ws/driver", websocketHub.handleDriver)

	return corsMiddleware(frontendOrigin, mux)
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

func parseVehicleType(vehicleType string) (tripv1.VehicleType, error) {
	switch strings.ToUpper(strings.TrimSpace(vehicleType)) {
	case "SEDAN":
		return tripv1.VehicleType_VEHICLE_TYPE_SEDAN, nil
	case "SUV":
		return tripv1.VehicleType_VEHICLE_TYPE_SUV, nil
	case "VAN":
		return tripv1.VehicleType_VEHICLE_TYPE_VAN, nil
	default:
		return tripv1.VehicleType_VEHICLE_TYPE_UNSPECIFIED,
			errors.New("vehicleType must be SEDAN, SUV, or VAN")
	}
}

func validHTTPCoordinate(point *inputGeoPoint) bool {
	return point != nil &&
		point.Latitude != nil &&
		point.Longitude != nil &&
		!math.IsNaN(*point.Latitude) &&
		!math.IsInf(*point.Latitude, 0) &&
		!math.IsNaN(*point.Longitude) &&
		!math.IsInf(*point.Longitude, 0) &&
		*point.Latitude >= -90 &&
		*point.Latitude <= 90 &&
		*point.Longitude >= -180 &&
		*point.Longitude <= 180
}

func isAllowedFrontendOrigin(configured, origin string) bool {
	if strings.TrimSpace(origin) == "" {
		return false
	}
	for _, allowed := range strings.Split(configured, ",") {
		if strings.TrimSpace(allowed) == origin {
			return true
		}
	}
	return origin == "http://localhost:3000" ||
		origin == "http://127.0.0.1:3000" ||
		origin == "http://[::1]:3000"
}

func corsMiddleware(frontendOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")

		if origin != "" && isAllowedFrontendOrigin(frontendOrigin, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}

		if r.Method == http.MethodOptions {
			if origin != "" && !isAllowedFrontendOrigin(frontendOrigin, origin) {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}

			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
