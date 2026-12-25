package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ratuhin1122/RideShare/services/trip/gen/tripv1"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const mongoTimeout = 5 * time.Second

var errNotFound = errors.New("not found")

// store keeps fares and trips. Get methods return errNotFound for unknown IDs.
type store interface {
	SaveFareQuote(ctx context.Context, quote *tripv1.FareQuote) error
	GetFareQuote(ctx context.Context, id string) (*tripv1.FareQuote, error)
	SaveTrip(ctx context.Context, trip *tripv1.Trip) error
	GetTrip(ctx context.Context, id string) (*tripv1.Trip, error)
	SetTripStatus(ctx context.Context, id, status string) error
}

type mongoStore struct {
	fares *mongo.Collection
	trips *mongo.Collection
}

// newMongoStore does not wait for MongoDB. The driver connects in the
// background and reconnects by itself.
func newMongoStore(uri, database string) (*mongoStore, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(mongoTimeout))
	if err != nil {
		return nil, fmt.Errorf("create MongoDB client: %w", err)
	}
	db := client.Database(database)
	return &mongoStore{fares: db.Collection("fares"), trips: db.Collection("trips")}, nil
}

// The documents below define what is stored, separately from the generated
// protobuf types.

type fareQuoteDocument struct {
	ID    string               `bson:"_id"`
	Fares []fareOptionDocument `bson:"fares"`
}

type fareOptionDocument struct {
	VehicleType    string `bson:"vehicleType"`
	FareMinorUnits int64  `bson:"fareMinorUnits"`
	CurrencyCode   string `bson:"currencyCode"`
}

type pointDocument struct {
	Latitude  float64 `bson:"latitude"`
	Longitude float64 `bson:"longitude"`
}

type tripDocument struct {
	ID              string        `bson:"_id"`
	RiderID         string        `bson:"riderId"`
	FareID          string        `bson:"fareId"`
	VehicleType     string        `bson:"vehicleType"`
	Pickup          pointDocument `bson:"pickup"`
	Destination     pointDocument `bson:"destination"`
	FareMinorUnits  int64         `bson:"fareMinorUnits"`
	CurrencyCode    string        `bson:"currencyCode"`
	DistanceMeters  int64         `bson:"distanceMeters"`
	DurationSeconds int64         `bson:"durationSeconds"`
	Status          string        `bson:"status"`
}

func (s *mongoStore) SaveFareQuote(ctx context.Context, quote *tripv1.FareQuote) error {
	document := fareQuoteDocument{ID: quote.Id}
	for _, fare := range quote.Fares {
		document.Fares = append(document.Fares, fareOptionDocument{
			VehicleType:    fmtVehicleType(fare.VehicleType),
			FareMinorUnits: fare.FareMinorUnits,
			CurrencyCode:   fare.CurrencyCode,
		})
	}
	_, err := s.fares.InsertOne(ctx, document)
	return err
}

func (s *mongoStore) GetFareQuote(ctx context.Context, id string) (*tripv1.FareQuote, error) {
	var document fareQuoteDocument
	if err := findByID(ctx, s.fares, id, &document); err != nil {
		return nil, err
	}
	quote := &tripv1.FareQuote{Id: document.ID}
	for _, fare := range document.Fares {
		quote.Fares = append(quote.Fares, &tripv1.FareOption{
			VehicleType:    vehicleTypeFromName(fare.VehicleType),
			FareMinorUnits: fare.FareMinorUnits,
			CurrencyCode:   fare.CurrencyCode,
		})
	}
	return quote, nil
}

func (s *mongoStore) SaveTrip(ctx context.Context, trip *tripv1.Trip) error {
	_, err := s.trips.InsertOne(ctx, tripDocument{
		ID:              trip.Id,
		RiderID:         trip.RiderId,
		FareID:          trip.FareId,
		VehicleType:     fmtVehicleType(trip.VehicleType),
		Pickup:          pointDocument{trip.Pickup.GetLatitude(), trip.Pickup.GetLongitude()},
		Destination:     pointDocument{trip.Destination.GetLatitude(), trip.Destination.GetLongitude()},
		FareMinorUnits:  trip.FareMinorUnits,
		CurrencyCode:    trip.CurrencyCode,
		DistanceMeters:  trip.DistanceMeters,
		DurationSeconds: trip.DurationSeconds,
		Status:          trip.Status,
	})
	return err
}

func (s *mongoStore) GetTrip(ctx context.Context, id string) (*tripv1.Trip, error) {
	var document tripDocument
	if err := findByID(ctx, s.trips, id, &document); err != nil {
		return nil, err
	}
	return &tripv1.Trip{
		Id:              document.ID,
		RiderId:         document.RiderID,
		FareId:          document.FareID,
		VehicleType:     vehicleTypeFromName(document.VehicleType),
		Pickup:          &tripv1.GeoPoint{Latitude: document.Pickup.Latitude, Longitude: document.Pickup.Longitude},
		Destination:     &tripv1.GeoPoint{Latitude: document.Destination.Latitude, Longitude: document.Destination.Longitude},
		FareMinorUnits:  document.FareMinorUnits,
		CurrencyCode:    document.CurrencyCode,
		DistanceMeters:  document.DistanceMeters,
		DurationSeconds: document.DurationSeconds,
		Status:          document.Status,
	}, nil
}

func (s *mongoStore) SetTripStatus(ctx context.Context, id, status string) error {
	result, err := s.trips.UpdateByID(ctx, id, bson.M{"$set": bson.M{"status": status}})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errNotFound
	}
	return nil
}

func findByID(ctx context.Context, collection *mongo.Collection, id string, document any) error {
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(document)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return errNotFound
	}
	return err
}

func vehicleTypeFromName(name string) tripv1.VehicleType {
	return tripv1.VehicleType(tripv1.VehicleType_value["VEHICLE_TYPE_"+name])
}
