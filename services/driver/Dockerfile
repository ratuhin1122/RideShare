FROM golang:1.27-alpine AS dev

WORKDIR /src
COPY go.mod go.sum ./
COPY . .
COPY dev-entrypoint.sh /dev-entrypoint.sh
ENV GOCACHE=/tmp/go-cache
RUN go build -o /tmp/driver-service . && mkdir -p /tmp/go-cache && chmod +x /tmp/driver-service /dev-entrypoint.sh && chown -R 65532:65532 /src /tmp/go-cache /tmp/driver-service
USER 65532:65532
EXPOSE 50052
ENTRYPOINT ["/dev-entrypoint.sh"]

FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
COPY main.go ./
COPY gen ./gen
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /driver-service .

FROM scratch

COPY --from=builder /driver-service /driver-service
USER 65532:65532
EXPOSE 50052
ENTRYPOINT ["/driver-service"]
