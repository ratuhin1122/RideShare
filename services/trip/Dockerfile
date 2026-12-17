FROM golang:1.27-alpine AS dev

WORKDIR /src
COPY go.mod go.sum ./
COPY . .
COPY dev-entrypoint.sh /dev-entrypoint.sh
ENV GOCACHE=/tmp/go-cache
RUN go build -o /tmp/trip-service . && mkdir -p /tmp/go-cache && chmod +x /tmp/trip-service /dev-entrypoint.sh && chown -R 65532:65532 /src /tmp/go-cache /tmp/trip-service
USER 65532:65532
EXPOSE 50051
ENTRYPOINT ["/dev-entrypoint.sh"]

FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
COPY main.go ./
COPY gen ./gen
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /trip-service .

FROM scratch

COPY --from=builder /trip-service /trip-service
USER 65532:65532
EXPOSE 50051
ENTRYPOINT ["/trip-service"]
