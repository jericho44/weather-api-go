# Weather API (Go)

A minimal, production‑ready Weather API built with Go. It fetches data from the free [Open‑Meteo](https://open-meteo.com/) API (no API key required).

## Endpoints

- `GET /health` — health check
- `GET /api/v1/weather/current?lat={latitude}&lon={longitude}&unit={metric|imperial}`
- `GET /api/v1/weather/forecast?lat={latitude}&lon={longitude}&days={1..16}&unit={metric|imperial}`

## Quick start

```bash
go run ./cmd/server
# or
make run
```

Then test:

```bash
curl "http://localhost:8080/health"
curl "http://localhost:8080/api/v1/weather/current?lat=-6.2&lon=106.8&unit=metric"
curl "http://localhost:8080/api/v1/weather/forecast?lat=-6.2&lon=106.8&days=3&unit=metric"
```

## Docker

```bash
make docker-build
make docker-run
# Server on http://localhost:8080
```

## Project layout

```
cmd/server/main.go
internal/config/config.go
internal/http/handlers.go
internal/http/middleware/logger.go
internal/weather/client.go
internal/weather/types.go
```

## Notes

- Units: `metric` → Celsius, km/h, mm; `imperial` → Fahrenheit, mph, inch.
- This project uses only one external dependency (`chi` router).
