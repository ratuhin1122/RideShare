package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/ratuhin1122/RideShare/services/driver/gen/driverv1"
	rabbitmq "github.com/ratuhin1122/RideShare/shared/messaging/rabbitmq"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func registerTestDriver(t *testing.T, server *driverServer, id string, carType driverv1.CarType) *driverv1.Driver {
	t.Helper()
	driver, err := server.RegisterDriver(context.Background(), &driverv1.RegisterDriverRequest{
		Id:        id,
		Name:      "Test Driver",
		CarType:   carType,
		Latitude:  24.8949,
		Longitude: 91.8687,
	})
	if err != nil {
		t.Fatalf("RegisterDriver returned error: %v", err)
	}
	return driver
}

func TestRegisterAndFindAvailableDrivers(t *testing.T) {
	server := newDriverServer()
	sedan := registerTestDriver(t, server, "sedan-1", driverv1.CarType_CAR_TYPE_SEDAN)
	registerTestDriver(t, server, "suv-1", driverv1.CarType_CAR_TYPE_SUV)

	response, err := server.FindAvailableDrivers(context.Background(), &driverv1.FindAvailableDriversRequest{
		CarType: driverv1.CarType_CAR_TYPE_SEDAN,
	})
	if err != nil {
		t.Fatalf("FindAvailableDrivers returned error: %v", err)
	}
	if len(response.Drivers) != 1 || response.Drivers[0].Id != sedan.Id {
		t.Fatalf("unexpected sedan drivers: %+v", response.Drivers)
	}
}

func TestRemoveDriver(t *testing.T) {
	server := newDriverServer()
	registerTestDriver(t, server, "van-1", driverv1.CarType_CAR_TYPE_VAN)

	removed, err := server.RemoveDriver(context.Background(), &driverv1.RemoveDriverRequest{Id: "van-1"})
	if err != nil {
		t.Fatalf("RemoveDriver returned error: %v", err)
	}
	if !removed.Removed {
		t.Fatal("RemoveDriver did not remove the registered driver")
	}

	response, err := server.FindAvailableDrivers(context.Background(), &driverv1.FindAvailableDriversRequest{
		CarType: driverv1.CarType_CAR_TYPE_VAN,
	})
	if err != nil {
		t.Fatalf("FindAvailableDrivers returned error: %v", err)
	}
	if len(response.Drivers) != 0 {
		t.Fatalf("removed driver still returned: %+v", response.Drivers)
	}
}

func TestRegisterRejectsInvalidCarType(t *testing.T) {
	server := newDriverServer()
	_, err := server.RegisterDriver(context.Background(), &driverv1.RegisterDriverRequest{
		Id:        "invalid",
		Name:      "Invalid",
		CarType:   driverv1.CarType_CAR_TYPE_UNSPECIFIED,
		Latitude:  24.8949,
		Longitude: 91.8687,
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status = %v, want InvalidArgument", status.Code(err))
	}
}

func TestDispatchTripCreatedToMatchingDriver(t *testing.T) {
	server := newDriverServer()
	registerTestDriver(t, server, "sedan-a", driverv1.CarType_CAR_TYPE_SEDAN)
	registerTestDriver(t, server, "suv-a", driverv1.CarType_CAR_TYPE_SUV)

	dispatched := make(chan map[string]any, 1)
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/internal/trips/dispatch" {
			t.Fatalf("unexpected gateway request: %s %s", r.Method, r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode gateway payload: %v", err)
		}
		dispatched <- payload
		w.WriteHeader(http.StatusAccepted)
	}))
	defer gateway.Close()

	eventBody := []byte(`{
		"event":"trip.created",
		"trip":{
			"id":"trip-1",
			"riderId":"rider-1",
			"fareId":"fare-1",
			"vehicleType":"SEDAN",
			"status":"CREATED",
			"pickup":{"latitude":24.8949,"longitude":91.8687},
			"destination":{"latitude":24.9,"longitude":91.87},
			"fareMinorUnits":365,
			"currencyCode":"USD"
		}
	}`)
	delivery := &rabbitmq.Delivery{
		Delivery: amqp.Delivery{Body: eventBody},
	}

	if err := server.dispatchTripCreated(context.Background(), gateway.URL, delivery); err != nil {
		t.Fatalf("dispatchTripCreated returned error: %v", err)
	}

	payload := <-dispatched
	if payload["driverId"] != "sedan-a" {
		t.Fatalf("dispatched driver = %v, want sedan-a", payload["driverId"])
	}
}
