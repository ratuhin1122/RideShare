FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /api-gateway .

FROM scratch

COPY --from=builder /api-gateway /api-gateway
USER 65532:65532
EXPOSE 8081
ENTRYPOINT ["/api-gateway"]
