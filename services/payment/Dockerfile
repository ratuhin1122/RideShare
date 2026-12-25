FROM golang:1.27-alpine AS dev

WORKDIR /src
COPY services/payment/go.mod services/payment/go.sum ./
COPY services/payment/main.go ./
COPY shared/go.mod shared/go.sum /shared/
COPY shared/messaging/rabbitmq /shared/messaging/rabbitmq
COPY shared/tracing /shared/tracing
ENV GOCACHE=/tmp/go-cache
RUN go build -o /tmp/payment-service . && mkdir -p /tmp/go-cache && chmod +x /tmp/payment-service && chown -R 65532:65532 /src /tmp/go-cache /tmp/payment-service
USER 65532:65532
EXPOSE 8082
ENTRYPOINT ["/tmp/payment-service"]

FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY services/payment/go.mod services/payment/go.sum ./
COPY services/payment/main.go ./
COPY shared/go.mod shared/go.sum /shared/
COPY shared/messaging/rabbitmq /shared/messaging/rabbitmq
COPY shared/tracing /shared/tracing
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /payment-service .

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /payment-service /payment-service
USER 65532:65532
EXPOSE 8082
ENTRYPOINT ["/payment-service"]
