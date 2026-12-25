FROM golang:1.27-alpine AS dev

WORKDIR /src
COPY services/driver/go.mod services/driver/go.sum ./
COPY services/driver/main.go ./
COPY services/driver/gen ./gen
COPY services/driver/dev-entrypoint.sh /dev-entrypoint.sh
COPY shared/go.mod shared/go.sum /shared/
COPY shared/messaging/rabbitmq /shared/messaging/rabbitmq
COPY shared/tracing /shared/tracing
ENV GOCACHE=/tmp/go-cache
RUN go build -o /tmp/driver-service . && mkdir -p /tmp/go-cache && chmod +x /tmp/driver-service /dev-entrypoint.sh && chown -R 65532:65532 /src /tmp/go-cache /tmp/driver-service
USER 65532:65532
EXPOSE 50052
ENTRYPOINT ["/dev-entrypoint.sh"]

FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY services/driver/go.mod services/driver/go.sum ./
COPY services/driver/main.go ./
COPY services/driver/gen ./gen
COPY shared/go.mod shared/go.sum /shared/
COPY shared/messaging/rabbitmq /shared/messaging/rabbitmq
COPY shared/tracing /shared/tracing
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /driver-service .

FROM scratch

COPY --from=builder /driver-service /driver-service
USER 65532:65532
EXPOSE 50052
ENTRYPOINT ["/driver-service"]
