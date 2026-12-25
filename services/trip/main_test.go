package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ratuhin1122/RideShare/services/trip/gen/tripv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPreviewTrip(t *testing.T) {
	osrm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/route/v1/driving/91.868700,24.894900;91.870000,24.900000" {
			t.Fatalf("unexpected OSRM path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("overview") != "full" ||
			r.URL.Query().Get("geometries") != "geojson" {
			t.Fatalf("missing OSRM route options: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"code":"Ok",
			"routes":[{
				"distance":753.8,
				"duration":60.4,
				"geometry":{"coordinates":[[91.8687,24.8949],[91.8700,24.9]]}
			}]
		}`))
	}))
	defer osrm.Close()

	server := newTripServer(osrm.URL, osrm.Client(), newMemoryStore())
	response, err := server.PreviewTrip(context.Background(), &tripv1.PreviewTripRequest{
		Pickup:      &tripv1.GeoPoint{Latitude: 24.8949, Longitude: 91.8687},
		Destination: &tripv1.GeoPoint{Latitude: 24.9, Longitude: 91.87},
	})

	if err != nil {
		t.Fatalf("PreviewTrip returned error: %v", err)
	}
	if response.DistanceMeters != 754 {
		t.Fatalf("distance = %d, want 754", response.DistanceMeters)
	}
	if response.DurationSeconds != 60 {
		t.Fatalf("duration = %d, want 60", response.DurationSeconds)
	}
	if len(response.Route) != 2 {
		t.Fatalf("route length = %d, want 2", len(response.Route))
	}
	if response.FareId == "" {
		t.Fatal("fare ID is empty")
	}
	if len(response.Fares) != 3 {
		t.Fatalf("fare count = %d, want 3", len(response.Fares))
	}
	if response.Fares[0].FareMinorUnits != 365 {
		t.Fatalf("Sedan fare = %d, want 365", response.Fares[0].FareMinorUnits)
	}
	if response.Fares[1].FareMinorUnits != 548 {
		t.Fatalf("SUV fare = %d, want 548", response.Fares[1].FareMinorUnits)
	}
	if response.Fares[2].FareMinorUnits != 676 {
		t.Fatalf("Van fare = %d, want 676", response.Fares[2].FareMinorUnits)
	}
	if response.EstimatedFareMinorUnits != 365 {
		t.Fatalf("estimated fare = %d, want 365", response.EstimatedFareMinorUnits)
	}

	storedFare, err := server.GetFare(context.Background(), &tripv1.GetFareRequest{Id: response.FareId})
	if err != nil {
		t.Fatalf("GetFare returned error: %v", err)
	}
	if storedFare.Id != response.FareId || len(storedFare.Fares) != 3 {
		t.Fatalf("unexpected stored fare quote: %+v", storedFare)
	}

	if response.Route[0].Latitude != 24.8949 ||
		response.Route[0].Longitude != 91.8687 {
		t.Fatalf("unexpected first route point: %+v", response.Route[0])
	}
}

func TestCalculateFareForVehicleTypes(t *testing.T) {
	tests := []struct {
		name        string
		vehicleType tripv1.VehicleType
		want        int64
	}{
		{name: "Sedan", vehicleType: tripv1.VehicleType_VEHICLE_TYPE_SEDAN, want: 365},
		{name: "SUV", vehicleType: tripv1.VehicleType_VEHICLE_TYPE_SUV, want: 548},
		{name: "Van", vehicleType: tripv1.VehicleType_VEHICLE_TYPE_VAN, want: 676},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fare, ok := calculateFare(test.vehicleType, 754, 60)
			if !ok {
				t.Fatalf("calculateFare did not support %v", test.vehicleType)
			}
			if fare != test.want {
				t.Fatalf("fare = %d, want %d", fare, test.want)
			}
		})
	}
}

func TestGetFareRejectsUnknownID(t *testing.T) {
	server := newTripServer(defaultOSRMBaseURL, http.DefaultClient, newMemoryStore())
	_, err := server.GetFare(context.Background(), &tripv1.GetFareRequest{Id: "missing"})

	if status.Code(err) != codes.NotFound {
		t.Fatalf("status = %v, want NotFound", status.Code(err))
	}
}

func TestCreateTrip(t *testing.T) {
	server := newTripServer(defaultOSRMBaseURL, http.DefaultClient, newMemoryStore())
	fareQuote, err := newFareQuote(754, 60)
	if err != nil {
		t.Fatalf("newFareQuote returned error: %v", err)
	}
	if err := server.store.SaveFareQuote(context.Background(), fareQuote); err != nil {
		t.Fatal(err)
	}

	trip, err := server.CreateTrip(context.Background(), &tripv1.CreateTripRequest{
		RiderId:     "rider-1",
		FareId:      fareQuote.Id,
		VehicleType: tripv1.VehicleType_VEHICLE_TYPE_SEDAN,
		Pickup:      &tripv1.GeoPoint{Latitude: 24.8949, Longitude: 91.8687},
		Destination: &tripv1.GeoPoint{Latitude: 24.9, Longitude: 91.87},
	})
	if err != nil {
		t.Fatalf("CreateTrip returned error: %v", err)
	}
	if trip.Id == "" || trip.Status != "CREATED" {
		t.Fatalf("unexpected trip: %+v", trip)
	}
	if trip.FareMinorUnits != 365 {
		t.Fatalf("fare = %d, want 365", trip.FareMinorUnits)
	}
}

func TestCreateTripRejectsUnknownFare(t *testing.T) {
	server := newTripServer(defaultOSRMBaseURL, http.DefaultClient, newMemoryStore())
	_, err := server.CreateTrip(context.Background(), &tripv1.CreateTripRequest{
		RiderId:     "rider-1",
		FareId:      "missing",
		VehicleType: tripv1.VehicleType_VEHICLE_TYPE_SEDAN,
		Pickup:      &tripv1.GeoPoint{Latitude: 24.8949, Longitude: 91.8687},
		Destination: &tripv1.GeoPoint{Latitude: 24.9, Longitude: 91.87},
	})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("status = %v, want NotFound", status.Code(err))
	}
}

func TestPreviewTripRejectsMissingCoordinates(t *testing.T) {
	server := newTripServer(defaultOSRMBaseURL, http.DefaultClient, newMemoryStore())
	_, err := server.PreviewTrip(context.Background(), &tripv1.PreviewTripRequest{})

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status = %v, want InvalidArgument", status.Code(err))
	}
}

func TestPreviewTripHandlesOSRMFailure(t *testing.T) {
	osrm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer osrm.Close()

	server := newTripServer(osrm.URL, osrm.Client(), newMemoryStore())
	_, err := server.PreviewTrip(context.Background(), &tripv1.PreviewTripRequest{
		Pickup:      &tripv1.GeoPoint{Latitude: 24.8949, Longitude: 91.8687},
		Destination: &tripv1.GeoPoint{Latitude: 24.9, Longitude: 91.87},
	})

	if status.Code(err) != codes.Unavailable {
		t.Fatalf("status = %v, want Unavailable", status.Code(err))
	}
}

func TestPaymentSucceededMarksTripPaidOnce(t *testing.T) {
	server := newTripServer("http://osrm.test", nil, newMemoryStore())
	if err := server.store.SaveTrip(context.Background(), &tripv1.Trip{
		Id:          "trip-1",
		RiderId:     "rider-1",
		Pickup:      &tripv1.GeoPoint{},
		Destination: &tripv1.GeoPoint{},
		Status:      "CREATED",
	}); err != nil {
		t.Fatal(err)
	}
	published := 0
	publishErr := errors.New("RabbitMQ is down")
	publish := func([]byte) error {
		if publishErr == nil {
			published++
		}
		return publishErr
	}
	body := []byte(`{"event":"payment.succeeded","tripId":"trip-1"}`)

	if err := server.handlePaymentSucceeded(context.Background(), body, publish); err == nil {
		t.Fatal("publish failure was not returned, so the message would be lost")
	}
	publishErr = nil
	for i := 0; i < 2; i++ {
		if err := server.handlePaymentSucceeded(context.Background(), body, publish); err != nil {
			t.Fatalf("handlePaymentSucceeded returned error: %v", err)
		}
	}
	if trip, err := server.store.GetTrip(context.Background(), "trip-1"); err != nil || trip.Status != "PAID" {
		t.Fatalf("trip = %v, %v; want PAID", trip, err)
	}
	if published != 1 {
		t.Fatalf("published %d trip.paid events, want 1", published)
	}
	if err := server.handlePaymentSucceeded(context.Background(), []byte(`{"tripId":"unknown"}`), publish); err != nil {
		t.Fatalf("unknown trip must be dropped, got %v", err)
	}
}
