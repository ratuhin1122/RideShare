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
