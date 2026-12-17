# API Gateway

The API gateway listens on port `8081` and exposes `GET /health`.

Run it from this directory:

```sh
go run .
```

By default, CORS allows the frontend at `http://localhost:3000`. Set
`FRONTEND_ORIGIN` to the frontend's origin when it runs elsewhere.

Run the gateway tests with:

```sh
go test ./...
```

## Docker and Kubernetes

From the repository root, build the local image and apply the Kubernetes
Deployment and Service:

```sh
docker build -t rideshare/api-gateway:local -f services/api-gateway/Dockerfile services/api-gateway
kubectl apply -f infra/k8s/api-gateway.yaml
kubectl port-forward service/api-gateway 8081:8081
```

With port forwarding running, check `http://localhost:8081/health`.

`POST /trip/preview` forwards pickup and destination coordinates to the trip
gRPC service. Example:

```json
{
  "pickup": {"latitude": 24.8949, "longitude": 91.8687},
  "destination": {"latitude": 24.9, "longitude": 91.87}
}
```

WebSocket endpoints:

- `ws://localhost:8081/ws/rider`
- `ws://localhost:8081/ws/driver?id=driver-1&name=Alex&carType=SEDAN&latitude=24.8949&longitude=91.8687`

Disconnecting a driver closes its in-memory registration.
