package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stripe/stripe-go/v81/webhook"
)

const testWebhookSecret = "whsec_unit_test"

func checkoutEvent(eventType, paymentStatus string) string {
	return `{"id":"evt_1","object":"event","api_version":"2020-01-01","type":"` + eventType + `",
		"data":{"object":{"id":"cs_test_1","object":"checkout.session","payment_status":"` + paymentStatus + `",
		"amount_total":340,"currency":"usd","metadata":{"trip_id":"trip-1","rider_id":"rider-1"}}}}`
}

func sendWebhook(handler http.Handler, body, signingSecret string, signedAt time.Time) int {
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload: []byte(body), Secret: signingSecret, Timestamp: signedAt,
	})
	request := httptest.NewRequest(http.MethodPost, "/webhook/stripe", strings.NewReader(body))
	request.Header.Set("Stripe-Signature", signed.Header)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response.Code
}

func TestStripeWebhookPublishesOnlyVerifiedPaidSessions(t *testing.T) {
	const completed = "checkout.session.completed"
	now := time.Now()
	tests := []struct {
		name          string
		body          string
		signingSecret string
		signedAt      time.Time
		wantStatus    int
		wantPublished int
	}{
		{"paid", checkoutEvent(completed, "paid"), testWebhookSecret, now, 200, 1},
		{"paid later", checkoutEvent("checkout.session.async_payment_succeeded", "paid"), testWebhookSecret, now, 200, 1},
		{"unpaid", checkoutEvent(completed, "unpaid"), testWebhookSecret, now, 200, 0},
		{"other event", checkoutEvent("checkout.session.expired", "paid"), testWebhookSecret, now, 200, 0},
		{"no trip", strings.Replace(checkoutEvent(completed, "paid"), "trip_id", "other", 1), testWebhookSecret, now, 200, 0},
		{"wrong secret", checkoutEvent(completed, "paid"), "whsec_wrong", now, 400, 0},
		{"old signature", checkoutEvent(completed, "paid"), testWebhookSecret, now.Add(-time.Hour), 400, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var published [][]byte
			handler := newStripeWebhook(testWebhookSecret, func(_ context.Context, body []byte) error {
				published = append(published, body)
				return nil
			})
			if status := sendWebhook(handler, test.body, test.signingSecret, test.signedAt); status != test.wantStatus {
				t.Fatalf("status = %d, want %d", status, test.wantStatus)
			}
			if len(published) != test.wantPublished {
				t.Fatalf("published %d events, want %d", len(published), test.wantPublished)
			}
			if test.wantPublished == 0 {
				return
			}
			var got paymentSucceededEvent
			if err := json.Unmarshal(published[0], &got); err != nil {
				t.Fatal(err)
			}
			want := paymentSucceededEvent{"payment.succeeded", "trip-1", "rider-1", "cs_test_1", 340, "USD"}
			if got != want {
				t.Fatalf("published %+v, want %+v", got, want)
			}
		})
	}
}

func TestStripeWebhookIgnoresDuplicates(t *testing.T) {
	published := 0
	handler := newStripeWebhook(testWebhookSecret, func(context.Context, []byte) error {
		published++
		return nil
	})
	var wait sync.WaitGroup
	for i := 0; i < 10; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			status := sendWebhook(handler, checkoutEvent("checkout.session.completed", "paid"), testWebhookSecret, time.Now())
			if status != http.StatusOK {
				t.Errorf("status = %d, want 200", status)
			}
		}()
	}
	wait.Wait()
	if published != 1 {
		t.Fatalf("published %d events, want 1", published)
	}
}

func TestStripeWebhookRetriesAfterPublishFailure(t *testing.T) {
	publishErr := errors.New("RabbitMQ is down")
	handler := newStripeWebhook(testWebhookSecret, func(context.Context, []byte) error { return publishErr })
	body := checkoutEvent("checkout.session.completed", "paid")

	if status := sendWebhook(handler, body, testWebhookSecret, time.Now()); status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 so Stripe retries", status)
	}
	publishErr = nil
	if status := sendWebhook(handler, body, testWebhookSecret, time.Now()); status != http.StatusOK {
		t.Fatalf("retry status = %d, want 200", status)
	}
	if !handler.published["cs_test_1"] {
		t.Fatal("retry was not published")
	}
}

func TestStripeWebhookRequiresConfiguredSecret(t *testing.T) {
	handler := newHandler("http://localhost:3000")
	status := sendWebhook(handler, checkoutEvent("checkout.session.completed", "paid"), "", time.Now())
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", status)
	}
}
