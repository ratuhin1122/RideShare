# RideShare

An Uber-like ride-sharing learning application built with Next.js, Go microservices, and local Kubernetes.

## Demo

![RideShare demo: booking, accepting and paying for a ride](web/public/videos/demo.gif)

## Tech Stack

- **Frontend:** Next.js, TypeScript, Leaflet
- **Backend (Go):** `api-gateway`, `trip`, `driver`, `payment`
- **Messaging & RPC:** gRPC, WebSocket, RabbitMQ
- **Database:** MongoDB
- **Payments & Routing:** Stripe (test mode), OSRM
- **Observability:** OpenTelemetry, Jaeger
- **Local Infra:** Docker Desktop Kubernetes, Tilt

## Project Structure

- `web/` — Next.js + TypeScript frontend
- `services/` — Go microservices (`api-gateway`, `trip`, `driver`, `payment`)
- `shared/` — Shared Go packages and utilities
- `proto/` — Protocol Buffer / gRPC definitions
- `infra/` — Kubernetes manifests, Tiltfile, and local infrastructure config

## Local Development

Tilt runs the API gateway and Next.js frontend on the `docker-desktop`
Kubernetes context only. Start the development environment from the repository
root with:

```sh
tilt up
```

Tilt forwards the frontend to `http://localhost:3000` and the API gateway to
`http://localhost:8081`. Frontend source changes use Next.js hot reload; gateway
source changes rebuild and restart the gateway process.

RabbitMQ is available locally through Tilt on AMQP port `5672` and the
management UI at `http://localhost:15672`. Development credentials are stored
in the `rabbitmq-credentials` Kubernetes Secret.

MongoDB stores fares and trips on a 1 GiB persistent volume, so they survive
restarts. Tilt forwards it on port `27017`; development credentials are in the
`mongodb-credentials` Kubernetes Secret. To erase the data, delete the
`mongodb` StatefulSet and then the `data-mongodb-0` PersistentVolumeClaim.

Jaeger shows OpenTelemetry traces from all Go services at
`http://localhost:16686`. Trace context travels in gRPC metadata, HTTP headers
and RabbitMQ message headers. Traces are kept in memory and cleared when Jaeger
restarts.

The shared Go package in `shared/messaging/rabbitmq` provides queue declaration,
publishing, consuming, and acknowledgement helpers.

The payment service consumes `trip.accepted`, creates Stripe test Checkout
sessions using the server-side fare, and sends the Checkout URL to the rider
through the API gateway. Create the `stripe-credentials` Kubernetes Secret with
your `sk_test_*` key first; see `services/payment/README.md`.
