# RideShare

An Uber-like ride-sharing learning application built with Next.js, Go microservices, and local Kubernetes.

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
