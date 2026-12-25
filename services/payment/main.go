package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	rabbitmq "github.com/ratuhin1122/RideShare/shared/messaging/rabbitmq"
	"github.com/ratuhin1122/RideShare/shared/tracing"
	"github.com/stripe/stripe-go/v81"
	checkoutsession "github.com/stripe/stripe-go/v81/checkout/session"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const (
	defaultListenAddress = ":8082"
	defaultQueueName     = "trip.accepted"
	maxCheckoutAttempts  = 5
	checkoutRetryDelay   = 3 * time.Second
)

type tripAcceptedEvent struct {
	Event string `json:"event"`
	Trip  struct {
		ID             string `json:"id"`
		RiderID        string `json:"riderId"`
		FareMinorUnits int64  `json:"fareMinorUnits"`
		CurrencyCode   string `json:"currencyCode"`
		Status         string `json:"status"`
	} `json:"trip"`
	Driver map[string]any `json:"driver"`
}

type checkoutService struct {
	successURL string
	cancelURL  string
	gatewayURL string
	httpClient *http.Client
}

func newCheckoutService() (*checkoutService, error) {
	stripeSecret := strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY"))
	if stripeSecret == "" {
		return nil, errors.New("STRIPE_SECRET_KEY is required")
	}
	if !strings.HasPrefix(stripeSecret, "sk_test_") {
		return nil, errors.New("STRIPE_SECRET_KEY must be a test mode key (sk_test_...)")
	}

	successURL := strings.TrimSpace(os.Getenv("PAYMENT_SUCCESS_URL"))
	if successURL == "" {
		successURL = "http://localhost:3000/rider/payment/success"
	}
	cancelURL := strings.TrimSpace(os.Getenv("PAYMENT_CANCEL_URL"))
	if cancelURL == "" {
		cancelURL = "http://localhost:3000/rider/payment/cancel"
	}
	gatewayURL := strings.TrimSpace(os.Getenv("API_GATEWAY_URL"))
	if gatewayURL == "" {
		gatewayURL = "http://api-gateway:8081"
	}

	stripe.Key = stripeSecret
	return &checkoutService{
		successURL: successURL,
		cancelURL:  cancelURL,
		gatewayURL: gatewayURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			// Passes the trace context to the gateway in HTTP headers.
			Transport: otelhttp.NewTransport(http.DefaultTransport),
		},
	}, nil
}

func (s *checkoutService) handleAccepted(ctx context.Context, event tripAcceptedEvent) error {
	if event.Event != "trip.accepted" {
		return nil
	}
	if event.Trip.ID == "" || event.Trip.RiderID == "" {
		return errors.New("trip accepted event has missing trip or rider ID")
	}
	if event.Trip.FareMinorUnits <= 0 {
		return errors.New("trip accepted event has invalid server fare")
	}

	currency := strings.ToLower(strings.TrimSpace(event.Trip.CurrencyCode))
	if currency == "" {
		currency = "usd"
	}

	params := &stripe.CheckoutSessionParams{
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String(s.successURL),
		CancelURL:  stripe.String(s.cancelURL),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Quantity: stripe.Int64(1),
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency:   stripe.String(currency),
					UnitAmount: stripe.Int64(event.Trip.FareMinorUnits),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String("RideShare trip"),
					},
				},
			},
		},
		Metadata: map[string]string{
			"trip_id":  event.Trip.ID,
			"rider_id": event.Trip.RiderID,
		},
	}
	params.Context = ctx
	// A retry for the same trip returns the same session instead of a new one.
	params.SetIdempotencyKey("checkout-" + event.Trip.ID)

	session, err := checkoutsession.New(params)
	if err != nil {
		return err
	}
	if session.URL == "" {
		return errors.New("Stripe Checkout returned no URL")
	}

	payload, err := json.Marshal(map[string]any{
		"tripId":         event.Trip.ID,
		"riderId":        event.Trip.RiderID,
		"checkoutUrl":    session.URL,
		"fareMinorUnits": event.Trip.FareMinorUnits,
		"currencyCode":   event.Trip.CurrencyCode,
		"status":         "CHECKOUT_READY",
	})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		strings.TrimRight(s.gatewayURL, "/")+"/internal/payments/checkout",
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := s.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return errors.New("gateway rejected Stripe Checkout URL")
	}
	return nil
}

// handleWithRetry covers short outages, such as the rider's page reconnecting.
// It gives up after a few attempts so one bad trip cannot block the queue.
func (s *checkoutService) handleWithRetry(ctx context.Context, event tripAcceptedEvent) {
	for attempt := 1; attempt <= maxCheckoutAttempts; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		err := s.handleAccepted(attemptCtx, event)
		cancel()
		if err == nil {
			return
		}
		log.Printf("checkout for trip %q (attempt %d/%d): %v", event.Trip.ID, attempt, maxCheckoutAttempts, err)
		if attempt < maxCheckoutAttempts {
			time.Sleep(checkoutRetryDelay)
		}
	}
	log.Printf("giving up on checkout for trip %q", event.Trip.ID)
}

func dialRabbitMQWithRetry(rabbitURL string) (*rabbitmq.Client, error) {
	var client *rabbitmq.Client
	var err error
	for attempt := 1; attempt <= 30; attempt++ {
		client, err = rabbitmq.Dial(rabbitURL)
		if err == nil {
			return client, nil
		}
		log.Printf("RabbitMQ not ready (attempt %d/30): %v", attempt, err)
		time.Sleep(2 * time.Second)
	}
	return nil, err
}

func main() {
	if err := tracing.Setup(context.Background()); err != nil {
		log.Printf("tracing disabled: %v", err)
	}

	checkout, err := newCheckoutService()
	if err != nil {
		log.Fatal(err)
	}

	listenAddress := strings.TrimSpace(os.Getenv("PAYMENT_LISTEN_ADDRESS"))
	if listenAddress == "" {
		listenAddress = defaultListenAddress
	}
	rabbitURL := strings.TrimSpace(os.Getenv("RABBITMQ_URL"))
	if rabbitURL == "" {
		rabbitURL = "amqp://rideshare:rideshare-dev-password@rabbitmq:5672/"
	}

	go func() {
		rabbitClient, err := dialRabbitMQWithRetry(rabbitURL)
		if err != nil {
			log.Printf("RabbitMQ unavailable; trip.accepted consumer disabled: %v", err)
			return
		}
		defer rabbitClient.Close()
		if _, err := rabbitClient.DeclareQueue(defaultQueueName); err != nil {
			log.Printf("declare trip.accepted queue: %v", err)
			return
		}
		consumeErr := rabbitClient.Consume(defaultQueueName, func(ctx context.Context, delivery *rabbitmq.Delivery) error {
			var event tripAcceptedEvent
			if err := json.Unmarshal(delivery.Delivery.Body, &event); err != nil {
				log.Printf("invalid trip.accepted event: %v", err)
				return delivery.Ack()
			}
			checkout.handleWithRetry(ctx, event)
			return delivery.Ack()
		})
		if consumeErr != nil {
			log.Printf("trip.accepted consumer stopped: %v", consumeErr)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              listenAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("payment service listening on %s", listenAddress)
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
