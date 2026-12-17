package main

import (
	"context"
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

	server := newTripServer(osrm.URL, osrm.Client())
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
	if response.Route[0].Latitude != 24.8949 ||
		response.Route[0].Longitude != 91.8687 {
		t.Fatalf("unexpected first route point: %+v", response.Route[0])
	}
}

func TestPreviewTripRejectsMissingCoordinates(t *testing.T) {
	server := newTripServer(defaultOSRMBaseURL, http.DefaultClient)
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

	server := newTripServer(osrm.URL, osrm.Client())
	_, err := server.PreviewTrip(context.Background(), &tripv1.PreviewTripRequest{
		Pickup:      &tripv1.GeoPoint{Latitude: 24.8949, Longitude: 91.8687},
		Destination: &tripv1.GeoPoint{Latitude: 24.9, Longitude: 91.87},
	})

	if status.Code(err) != codes.Unavailable {
		t.Fatalf("status = %v, want Unavailable", status.Code(err))
	}
}
