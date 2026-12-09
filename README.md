# ECO Hospitality Command Center

A hotel operations dashboard for room status, reservation turnover, housekeeping workload, and guest-service incidents. Domain data is validated before deterministic daily operations KPIs are calculated.

## Run locally

```powershell
go run ./cmd/demo
go run ./cmd/server
```

The demo prints sample KPIs for December 9, 2026. The HTTP service listens on `127.0.0.1:8080` by default; set `HTTP_ADDR` to change the bind address.

| Endpoint | Description |
| --- | --- |
| `GET /health` | Service health |
| `GET /api/dashboard?date=YYYY-MM-DD` | Occupancy, arrivals, departures, and service workload |
| `GET /api/rooms` | Room inventory and readiness |
| `GET /api/reservations` | Reservation register |
| `GET /api/housekeeping` | Housekeeping task board |
| `GET /api/incidents` | Guest-service incident queue |

## Verify

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

Read [docs/architecture.md](docs/architecture.md) for the domain contract and [the project site](https://simoouahbighalinoa.github.io/eco-hospitality-command-center/) for the overview.
