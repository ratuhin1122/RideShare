package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stripe/stripe-go/v81"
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

func TestNewCheckoutServiceRequiresTestKey(t *testing.T) {
	for key, wantOK := range map[string]bool{
		"":            false,
		"sk_live_abc": false,
		"sk_test_abc": true,
	} {
		t.Setenv("STRIPE_SECRET_KEY", key)
		if _, err := newCheckoutService(); (err == nil) != wantOK {
			t.Fatalf("key %q: err = %v, want ok = %v", key, err, wantOK)
		}
	}
}

func TestHandleAcceptedSendsCheckoutURLToRider(t *testing.T) {
	var amount, currency, idempotencyKey string
	fakeStripe := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		amount = r.PostForm.Get("line_items[0][price_data][unit_amount]")
		currency = r.PostForm.Get("line_items[0][price_data][currency]")
		idempotencyKey = r.Header.Get("Idempotency-Key")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"cs_test_1","url":"https://checkout.stripe.test/1"}`))
	}))
	defer fakeStripe.Close()
	originalBackend := stripe.GetBackend(stripe.APIBackend)
	defer stripe.SetBackend(stripe.APIBackend, originalBackend)
	stripe.SetBackend(stripe.APIBackend, stripe.GetBackendWithConfig(
		stripe.APIBackend,
		&stripe.BackendConfig{URL: stripe.String(fakeStripe.URL)},
	))

	var path string
	var sent map[string]any
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&sent)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer gateway.Close()

	t.Setenv("STRIPE_SECRET_KEY", "sk_test_abc")
	t.Setenv("API_GATEWAY_URL", gateway.URL)
	service, err := newCheckoutService()
	if err != nil {
		t.Fatalf("newCheckoutService returned error: %v", err)
	}

	event := tripAcceptedEvent{Event: "trip.accepted"}
	event.Trip.ID = "trip-1"
	event.Trip.RiderID = "rider-1"
	event.Trip.FareMinorUnits = 365
	event.Trip.CurrencyCode = "USD"
	if err := service.handleAccepted(context.Background(), event); err != nil {
		t.Fatalf("handleAccepted returned error: %v", err)
	}

	if amount != "365" || currency != "usd" || idempotencyKey != "checkout-trip-1" {
		t.Fatalf("Stripe got amount=%q currency=%q idempotency key=%q", amount, currency, idempotencyKey)
	}
	if path != "/internal/payments/checkout" ||
		sent["riderId"] != "rider-1" ||
		sent["checkoutUrl"] != "https://checkout.stripe.test/1" {
		t.Fatalf("gateway got %s %+v", path, sent)
	}
}
