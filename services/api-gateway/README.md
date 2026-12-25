# API Gateway

The API gateway listens on port `8081` and exposes `GET /health`.

Run it from this directory:

```sh
go run .
```

By default, CORS allows the frontend at `http://localhost:3000`. Set
`FRONTEND_ORIGIN` to the frontend's origin when it runs elsewhere.

Run the gateway tests with:

```sh
go test ./...
```

## Docker and Kubernetes

From the repository root, build the local image and apply the Kubernetes
Deployment and Service:

```sh
docker build -t rideshare/api-gateway:local -f services/api-gateway/Dockerfile services/api-gateway
kubectl apply -f infra/k8s/api-gateway.yaml
kubectl port-forward service/api-gateway 8081:8081
```

With port forwarding running, check `http://localhost:8081/health`.

`POST /trip/preview` forwards pickup and destination coordinates to the trip
gRPC service. Example:

```json
{
  "pickup": {"latitude": 24.8949, "longitude": 91.8687},
  "destination": {"latitude": 24.9, "longitude": 91.87}
}
```

WebSocket endpoints:

- `ws://localhost:8081/ws/rider`
- `ws://localhost:8081/ws/driver?id=driver-1&name=Alex&carType=SEDAN&latitude=24.8949&longitude=91.8687`

Disconnecting a driver closes its in-memory registration.

## Tracing

With `OTEL_EXPORTER_OTLP_ENDPOINT` set, the gateway sends OpenTelemetry traces
for HTTP requests and its gRPC calls. Health checks, CORS preflights and
WebSocket connections are not traced.

## Stripe webhook

`POST /webhook/stripe` verifies Stripe's signature and publishes
`payment.succeeded` to RabbitMQ once per paid Checkout Session. Handled sessions
are remembered in memory, so a gateway restart forgets them.

Stripe cannot reach a local cluster, so the `stripe-cli` pod forwards its events
to the gateway. It uses the test key in `stripe-credentials`, so you do not need
to install the Stripe CLI or log in:

```powershell
kubectl --context docker-desktop apply -f infra/k8s/stripe-cli.yaml
```

Store its signing secret in the existing `stripe-credentials` Secret once, then
restart the gateway:

```powershell
$secret = kubectl --context docker-desktop exec deploy/stripe-cli -- stripe listen --print-secret
kubectl --context docker-desktop patch secret stripe-credentials -p "stringData: {webhook-secret: $secret}"
kubectl --context docker-desktop rollout restart deploy/api-gateway
```

Until the secret is set, the endpoint answers `503`.
