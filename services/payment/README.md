# Payment Service

The payment service listens on port `8082`, exposes `GET /health`, and consumes
`trip.accepted` RabbitMQ messages.

For each accepted trip, it uses the trip's server-provided fare in minor units
to create a Stripe Checkout Session in test mode, then sends the Checkout URL to
the rider through the API gateway.

Configure the `stripe-credentials` Kubernetes Secret with a real Stripe test
secret key before creating real Checkout sessions:

```yaml
stringData:
  secret-key: sk_test_your_test_key
  publishable-key: pk_test_your_test_key
```

Run tests with:

```powershell
go test ./...
```
