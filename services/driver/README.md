# Driver Service

The driver gRPC service listens on `:50052` and stores available drivers in
memory.

Run it locally:

```powershell
go run .
```

RPCs:

- `RegisterDriver` — registers or replaces a driver by ID.
- `RemoveDriver` — removes a driver by ID.
- `FindAvailableDrivers` — returns available drivers for Sedan, SUV, or Van.

Run tests with:

```powershell
go test ./...
```
