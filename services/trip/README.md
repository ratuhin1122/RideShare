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
