# Payment Service

The payment service listens on port `8082`, exposes `GET /health`, and consumes
`trip.accepted` RabbitMQ messages.

For each accepted trip, it uses the trip's server-provided fare in minor units
to create a Stripe Checkout Session in test mode, then sends the Checkout URL to
the rider through the API gateway.

The Stripe key is read from the `stripe-credentials` Kubernetes Secret, which is
not stored in Git. Create it once with your Stripe **test** secret key:

```powershell
kubectl --context docker-desktop create secret generic stripe-credentials --from-literal=secret-key=sk_test_your_test_key
```

The service refuses to start with a key that does not begin with `sk_test_`.
Failed checkouts are tried 5 times, 3 seconds apart, then logged and dropped.

Run tests with:

```powershell
go test ./...
```
