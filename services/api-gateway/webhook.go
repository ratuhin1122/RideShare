package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/webhook"
)

const (
	paymentSucceededQueue = "payment.succeeded"
	maxWebhookBytes       = 64 * 1024
)

type paymentSucceededEvent struct {
	Event             string `json:"event"`
	TripID            string `json:"tripId"`
	RiderID           string `json:"riderId"`
	CheckoutSessionID string `json:"checkoutSessionId"`
	AmountMinorUnits  int64  `json:"amountMinorUnits"`
	CurrencyCode      string `json:"currencyCode"`
}

type stripeWebhook struct {
	secret  string
	publish func(ctx context.Context, body []byte) error // nil when RabbitMQ is unavailable

	mu        sync.Mutex
	published map[string]bool // Checkout Session IDs already published
}

func newStripeWebhook(secret string, publish func(context.Context, []byte) error) *stripeWebhook {
	return &stripeWebhook{secret: secret, publish: publish, published: make(map[string]bool)}
}

// ServeHTTP answers 200 for events it handled or ignored. Any other status makes
// Stripe send the event again later.
func (h *stripeWebhook) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Never verify against an empty secret: anyone could sign with it.
	if h.secret == "" {
		http.Error(w, "Stripe webhook is not configured", http.StatusServiceUnavailable)
		return
	}

	// The signature covers the exact bytes, so read the body before parsing it.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBytes))
	if err != nil {
		http.Error(w, "could not read request body", http.StatusBadRequest)
		return
	}
	event, err := webhook.ConstructEventWithOptions(
		body,
		r.Header.Get("Stripe-Signature"),
		h.secret,
		// The account's API version may differ from the one this library expects.
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true},
	)
	if err != nil {
		log.Printf("reject Stripe webhook: %v", err)
		http.Error(w, "invalid Stripe webhook", http.StatusBadRequest)
		return
	}

	// Some payment methods finish after checkout, so Stripe reports those with
	// the async event.
	if event.Type != stripe.EventTypeCheckoutSessionCompleted &&
		event.Type != stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded {
		w.WriteHeader(http.StatusOK)
		return
	}
	var session stripe.CheckoutSession
	if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
		http.Error(w, "invalid Checkout Session", http.StatusBadRequest)
		return
	}
	if session.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid {
		w.WriteHeader(http.StatusOK)
		return
	}
	if session.ID == "" || session.Metadata["trip_id"] == "" {
		log.Printf("ignore paid Checkout Session %q without a trip", session.ID)
		w.WriteHeader(http.StatusOK)
		return
	}

	if err := h.publishOnce(r.Context(), &session); err != nil {
		log.Printf("publish payment.succeeded: %v", err)
		http.Error(w, "could not publish payment", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// publishOnce holds the lock while publishing, so two copies of the same event
// arriving together cannot both be published. A failed publish is not recorded,
// so Stripe's retry can succeed.
func (h *stripeWebhook) publishOnce(ctx context.Context, session *stripe.CheckoutSession) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.published[session.ID] {
		return nil
	}
	if h.publish == nil {
		return errors.New("RabbitMQ is unavailable")
	}

	body, err := json.Marshal(paymentSucceededEvent{
		Event:             "payment.succeeded",
		TripID:            session.Metadata["trip_id"],
		RiderID:           session.Metadata["rider_id"],
		CheckoutSessionID: session.ID,
		AmountMinorUnits:  session.AmountTotal,
		CurrencyCode:      strings.ToUpper(string(session.Currency)),
	})
	if err != nil {
		return err
	}
	if err := h.publish(ctx, body); err != nil {
		return err
	}
	h.published[session.ID] = true
	return nil
}
