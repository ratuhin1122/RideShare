---
description: Project overview, tech stack, and development rules for the RideShare learning app.
---

# RideShare Project Rules

## Project Overview

We are building an Uber-like ride-sharing learning application. Keep architecture and implementations straightforward and educational.

## Tech Stack

- **Frontend:** Next.js, TypeScript, Leaflet
- **Backend Microservices (Go):** `api-gateway`, `trip`, `driver`, `payment`
- **Service Communication & Messaging:** gRPC, WebSocket, RabbitMQ
- **Database:** MongoDB
- **Payments & Routing:** Stripe (test mode), OSRM
- **Observability:** OpenTelemetry, Jaeger
- **Local Infrastructure & Orchestration:** Docker Desktop Kubernetes, Tilt

## Development & Assistant Guidelines

1. **Strict Scope:** Do only the specific task requested. Do not add unrequested features, refactors, or speculative abstractions.
2. **Keep Code Simple:** Favor readable, minimal, idiomatic code suitable for a learning project over complex patterns or premature optimization.
3. **Explain Changes:** Clearly explain what was added or modified and why.
4. **Provide Testing Instructions:** Always include clear, actionable steps on how to verify and test the changes.
5. **UI Design Template:** Always reuse the shared design tokens and presets in `web/config/design.ts` and CSS theme variables in `web/app/globals.css` (supporting both light and dark modes) for all frontend UI work.
