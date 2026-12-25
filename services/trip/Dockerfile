FROM golang:1.27-alpine AS dev

WORKDIR /src
COPY services/trip/go.mod services/trip/go.sum ./
COPY services/trip/main.go ./
COPY services/trip/store.go ./
COPY services/trip/gen ./gen
COPY services/trip/dev-entrypoint.sh /dev-entrypoint.sh
COPY shared/go.mod shared/go.sum /shared/
COPY shared/messaging/rabbitmq /shared/messaging/rabbitmq
COPY shared/tracing /shared/tracing
ENV GOCACHE=/tmp/go-cache
RUN go build -o /tmp/trip-service . && mkdir -p /tmp/go-cache && chmod +x /tmp/trip-service /dev-entrypoint.sh && chown -R 65532:65532 /src /tmp/go-cache /tmp/trip-service
USER 65532:65532
EXPOSE 50051
ENTRYPOINT ["/dev-entrypoint.sh"]

FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY services/trip/go.mod services/trip/go.sum ./
COPY services/trip/main.go ./
COPY services/trip/store.go ./
COPY services/trip/gen ./gen
COPY shared/go.mod shared/go.sum /shared/
COPY shared/messaging/rabbitmq /shared/messaging/rabbitmq
COPY shared/tracing /shared/tracing
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /trip-service .

FROM scratch

COPY --from=builder /trip-service /trip-service
USER 65532:65532
EXPOSE 50051
ENTRYPOINT ["/trip-service"]
