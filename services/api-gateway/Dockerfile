FROM golang:1.27-alpine AS dev

WORKDIR /src
COPY services/api-gateway/go.mod services/api-gateway/go.sum ./
COPY services/api-gateway/main.go ./
COPY services/api-gateway/websocket.go ./
COPY services/api-gateway/webhook.go ./
COPY services/api-gateway/tracing.go ./
COPY services/api-gateway/dev-entrypoint.sh /dev-entrypoint.sh
COPY services/trip/go.mod services/trip/go.sum /trip/
COPY services/trip/gen /trip/gen
COPY shared/go.mod shared/go.sum /shared/
COPY shared/messaging/rabbitmq /shared/messaging/rabbitmq
COPY shared/tracing /shared/tracing
COPY services/driver/go.mod services/driver/go.sum /driver/
COPY services/driver/gen /driver/gen
ENV GOCACHE=/tmp/go-cache
EXPOSE 8081
# Compile now: Stripe is too slow to compile inside the CPU-limited pod.
RUN go build -o /tmp/api-gateway .
RUN chmod +x /dev-entrypoint.sh && mkdir -p /tmp/go-cache && chown -R 65532:65532 /src /trip /driver /tmp/go-cache /tmp/api-gateway
USER 65532:65532
ENTRYPOINT ["/dev-entrypoint.sh"]

FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY services/api-gateway/go.mod services/api-gateway/go.sum ./
COPY services/api-gateway/main.go ./
COPY services/api-gateway/websocket.go ./
COPY services/api-gateway/webhook.go ./
COPY services/api-gateway/tracing.go ./
COPY services/trip/go.mod services/trip/go.sum /trip/
COPY services/trip/gen /trip/gen
COPY shared/go.mod shared/go.sum /shared/
COPY shared/messaging/rabbitmq /shared/messaging/rabbitmq
COPY shared/tracing /shared/tracing
COPY services/driver/go.mod services/driver/go.sum /driver/
COPY services/driver/gen /driver/gen
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /api-gateway .

FROM scratch

COPY --from=builder /api-gateway /api-gateway
USER 65532:65532
EXPOSE 8081
ENTRYPOINT ["/api-gateway"]
