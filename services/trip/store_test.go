package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ratuhin1122/RideShare/services/trip/gen/tripv1"
	"google.golang.org/protobuf/proto"
)

// memoryStore lets the other tests run without MongoDB.
type memoryStore struct {
	fares map[string]*tripv1.FareQuote
	trips map[string]*tripv1.Trip
}

func newMemoryStore() *memoryStore {
	return &memoryStore{fares: map[string]*tripv1.FareQuote{}, trips: map[string]*tripv1.Trip{}}
}

func (s *memoryStore) SaveFareQuote(_ context.Context, quote *tripv1.FareQuote) error {
	s.fares[quote.Id] = quote
	return nil
}

func (s *memoryStore) GetFareQuote(_ context.Context, id string) (*tripv1.FareQuote, error) {
	if quote := s.fares[id]; quote != nil {
		return quote, nil
	}
	return nil, errNotFound
}

func (s *memoryStore) SaveTrip(_ context.Context, trip *tripv1.Trip) error {
	s.trips[trip.Id] = trip
	return nil
}

func (s *memoryStore) GetTrip(_ context.Context, id string) (*tripv1.Trip, error) {
	if trip := s.trips[id]; trip != nil {
		return proto.Clone(trip).(*tripv1.Trip), nil
	}
	return nil, errNotFound
}

func (s *memoryStore) SetTripStatus(_ context.Context, id, status string) error {
	if s.trips[id] == nil {
		return errNotFound
	}
	s.trips[id].Status = status
	return nil
}

func TestMongoStore(t *testing.T) {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		t.Skip("MONGODB_URI is not set")
	}
	ctx := context.Background()
	database := fmt.Sprintf("rideshare_test_%d", time.Now().UnixNano())
	first, err := newMongoStore(uri, database)
	if err != nil {
		t.Fatal(err)
	}
	defer first.trips.Database().Drop(ctx)

	quote, err := newFareQuote(754, 60)
	if err != nil {
		t.Fatal(err)
	}
	trip := &tripv1.Trip{
		Id: "trip-1", RiderId: "rider-1", FareId: quote.Id,
		VehicleType:    tripv1.VehicleType_VEHICLE_TYPE_SUV,
		Pickup:         &tripv1.GeoPoint{Latitude: 24.8949, Longitude: 91.8687},
		Destination:    &tripv1.GeoPoint{Latitude: 24.9, Longitude: 91.87},
		FareMinorUnits: 548, CurrencyCode: "USD", DistanceMeters: 754, DurationSeconds: 60,
		Status: "CREATED",
	}
	if err := first.SaveFareQuote(ctx, quote); err != nil {
		t.Fatalf("SaveFareQuote: %v", err)
	}
	if err := first.SaveTrip(ctx, trip); err != nil {
		t.Fatalf("SaveTrip: %v", err)
	}
	if err := first.SetTripStatus(ctx, trip.Id, statusPaid); err != nil {
		t.Fatalf("SetTripStatus: %v", err)
	}
	trip.Status = statusPaid

	// A second connection reads what the first one wrote.
	second, err := newMongoStore(uri, database)
	if err != nil {
		t.Fatal(err)
	}
	gotQuote, err := second.GetFareQuote(ctx, quote.Id)
	if err != nil || !proto.Equal(gotQuote, quote) {
		t.Fatalf("GetFareQuote = %v, %v; want %v", gotQuote, err, quote)
	}
	gotTrip, err := second.GetTrip(ctx, trip.Id)
	if err != nil || !proto.Equal(gotTrip, trip) {
		t.Fatalf("GetTrip = %v, %v; want %v", gotTrip, err, trip)
	}

	_, fareErr := second.GetFareQuote(ctx, "missing")
	_, tripErr := second.GetTrip(ctx, "missing")
	statusErr := second.SetTripStatus(ctx, "missing", statusPaid)
	for _, err := range []error{fareErr, tripErr, statusErr} {
		if !errors.Is(err, errNotFound) {
			t.Fatalf("missing ID: err = %v, want errNotFound", err)
		}
	}
}
