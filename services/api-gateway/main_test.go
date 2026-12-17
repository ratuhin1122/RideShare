package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ratuhin1122/RideShare/services/trip/gen/tripv1"
	"google.golang.org/grpc"
)

type fakeTripPreviewClient struct {
	response *tripv1.PreviewTripResponse
	request  *tripv1.PreviewTripRequest
	err      error
}

func (c *fakeTripPreviewClient) PreviewTrip(
	ctx context.Context,
	request *tripv1.PreviewTripRequest,
	options ...grpc.CallOption,
) (*tripv1.PreviewTripResponse, error) {
	c.request = request
	return c.response, c.err
}

func TestHealth(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
	if body := strings.TrimSpace(response.Body.String()); body != `{"status":"ok"}` {
		t.Fatalf("body = %q, want {\"status\":\"ok\"}", body)
	}
}

func TestHealthRejectsNonGetMethods(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodPost, "/health", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if allow := response.Header().Get("Allow"); allow != "GET, OPTIONS" {
		t.Fatalf("Allow = %q, want GET, OPTIONS", allow)
	}
}

func TestCORSAllowsConfiguredFrontend(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodOptions, "/health", nil)
	request.Header.Set("Origin", defaultFrontendOrigin)
	request.Header.Set("Access-Control-Request-Method", "GET")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if allowOrigin := response.Header().Get("Access-Control-Allow-Origin"); allowOrigin != defaultFrontendOrigin {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", allowOrigin, defaultFrontendOrigin)
	}
	if allowMethods := response.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(allowMethods, "GET") {
		t.Fatalf("Access-Control-Allow-Methods = %q, want it to include GET", allowMethods)
	}
	if vary := response.Header().Get("Vary"); vary != "Origin" {
		t.Fatalf("Vary = %q, want Origin", vary)
	}
}

func TestCORSRejectsUnconfiguredFrontendPreflight(t *testing.T) {
	handler := newHandler(defaultFrontendOrigin)
	request := httptest.NewRequest(http.MethodOptions, "/health", nil)
	request.Header.Set("Origin", "https://untrusted.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}
	if allowOrigin := response.Header().Get("Access-Control-Allow-Origin"); allowOrigin != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want no allowed origin", allowOrigin)
	}
}

func TestTripPreview(t *testing.T) {
	fakeClient := &fakeTripPreviewClient{
		response: &tripv1.PreviewTripResponse{
			DistanceMeters:          754,
			DurationSeconds:         60,
			EstimatedFareMinorUnits: 365,
			CurrencyCode:            "USD",
			FareId:                  "fare-123",
			Route: []*tripv1.GeoPoint{
				{Latitude: 24.8949, Longitude: 91.8687},
				{Latitude: 24.9, Longitude: 91.87},
			},
			Fares: []*tripv1.FareOption{
				{VehicleType: tripv1.VehicleType_VEHICLE_TYPE_SEDAN, FareMinorUnits: 365, CurrencyCode: "USD"},
				{VehicleType: tripv1.VehicleType_VEHICLE_TYPE_SUV, FareMinorUnits: 548, CurrencyCode: "USD"},
				{VehicleType: tripv1.VehicleType_VEHICLE_TYPE_VAN, FareMinorUnits: 676, CurrencyCode: "USD"},
			},
		},
	}
	handler := newHandlerWithTrip(defaultFrontendOrigin, fakeClient)
	request := httptest.NewRequest(
		http.MethodPost,
		"/trip/preview",
		strings.NewReader(`{"pickup":{"latitude":24.8949,"longitude":91.8687},"destination":{"latitude":24.9,"longitude":91.87}}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	if fakeClient.request == nil ||
		fakeClient.request.Pickup.Latitude != 24.8949 ||
		fakeClient.request.Destination.Latitude != 24.9 {
		t.Fatalf("unexpected gRPC request: %+v", fakeClient.request)
	}

	var body previewTripResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.DistanceMeters != 754 || body.FareID != "fare-123" || len(body.Fares) != 3 {
		t.Fatalf("unexpected response: %+v", body)
	}
	if body.Fares[0].VehicleType != "SEDAN" {
		t.Fatalf("Sedan vehicle type = %q, want SEDAN", body.Fares[0].VehicleType)
	}
}

func TestTripPreviewRequiresCoordinates(t *testing.T) {
	handler := newHandlerWithTrip(defaultFrontendOrigin, &fakeTripPreviewClient{})
	request := httptest.NewRequest(http.MethodPost, "/trip/preview", strings.NewReader(`{"pickup":{},"destination":{}}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want BadRequest", response.Code)
	}
}
