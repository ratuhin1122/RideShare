# Trip Service API

The versioned trip contract is in `proto/trip/v1/trip.proto`. Generated Go
messages and gRPC client/server interfaces are in `gen/tripv1`.

Regenerate from the repository root with `protoc` 29.3 and the Go plugins
installed:

```powershell
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

protoc -I . `
  --go_out=services\trip `
  --go_opt=module=github.com/ratuhin1122/RideShare/services/trip `
  --go-grpc_out=services\trip `
  --go-grpc_opt=module=github.com/ratuhin1122/RideShare/services/trip `
  proto\trip\v1\trip.proto
```

  ## Run as gRPC

  The service listens on `:50051` and calls `https://router.project-osrm.org`
  for route previews. Set `OSRM_BASE_URL` to use a different OSRM server.

  ```powershell
  go run .
  ```

  ## Fare previews

  `PreviewTrip` stores a `FareQuote` in MongoDB for the OSRM route and returns
  its ID plus Sedan, SUV, and Van options. Fares are calculated in USD minor units
  (cents) using a base price, a per-kilometer rate, and a per-minute rate:

  - Sedan: 250 cents base, 120 cents/km, 25 cents/minute
  - SUV: 400 cents base, 150 cents/km, 35 cents/minute
  - Van: 500 cents base, 180 cents/km, 40 cents/minute

  Use `GetFare` with the returned ID to retrieve the same quote.

  ## Storage

  Fares and trips are stored in the `fares` and `trips` collections of the
  `rideshare` MongoDB database, set by `MONGODB_URI`. The MongoDB test is skipped
  unless `MONGODB_URI` is set; it uses its own temporary database.
