package main

import (
	"context"
	"testing"
)

func TestHandleAcceptedRejectsMissingFare(t *testing.T) {
	service := &checkoutService{
		successURL: "http://localhost/rider?payment=success",
		cancelURL:  "http://localhost/rider?payment=cancel",
		gatewayURL: "http://localhost:8081",
		httpClient: nil,
	}
	event := tripAcceptedEvent{}
	event.Event = "trip.accepted"
	event.Trip.ID = "trip-1"
	event.Trip.RiderID = "rider-1"
	event.Trip.FareMinorUnits = 0

	err := service.handleAccepted(context.Background(), event)
	if err == nil {
		t.Fatal("handleAccepted accepted an invalid server fare")
	}
}

func TestHandleAcceptedIgnoresOtherEvents(t *testing.T) {
	service := &checkoutService{}
	event := tripAcceptedEvent{Event: "trip.created"}
	if err := service.handleAccepted(context.Background(), event); err != nil {
		t.Fatalf("handleAccepted returned error: %v", err)
	}
}
