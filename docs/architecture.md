# Hospitality Command Center Architecture

The project is a dependency-free Go application with an in-memory hotel operations fixture and read-only HTTP API.

## Domain model

- **Rooms** have validated readiness states: ready, occupied, dirty, or maintenance.
- **Reservations** refer to known rooms, have valid ISO arrival/departure dates, and use an explicit booking lifecycle. Daily arrivals include confirmed reservations arriving that day; departures include in-house reservations leaving that day.
- **Housekeeping tasks** and **service incidents** reference a known room and use constrained workflow states. Resolved incidents and completed tasks are excluded from open-work counts.
- `Operations.Validate` checks unique identifiers and cross-record consistency. `Dashboard(date)` calculates occupancy, turnover, room-service, and urgent-incident metrics for the requested date.

## Request flow

`cmd/server` serves the `internal/commandcenter` API. `/api/dashboard?date=YYYY-MM-DD` returns a deterministic date-scoped view; rooms, reservations, housekeeping, and incidents are exposed through separate JSON endpoints. The sample fixture makes local development reproducible without a property-management system or guest data.
