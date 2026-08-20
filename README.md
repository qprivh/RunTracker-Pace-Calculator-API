# 🏃 RunTracker - Pace Calculator & Race Predictor REST API

A high-performance, lightweight REST API built with Go (using the standard `net/http` package) to log running sessions, automatically calculate average pace, and predict finish times for upcoming races (such as Half Marathons, Marathons, and elevation-heavy Trail races) using historical running data.

---

## 🌟 Key Features

- **Session Logging:** Log runs with distance (km), duration (minutes), date, and optional notes.
- **Automated Pace Calculation:** Computes exact decimal pace and human-readable pace strings (e.g. `5:12 min/km`).
- **Data Persistence:** Thread-safe in-memory store.
- **Smart Race Predictor:**
  - Uses **Pete Riegel's Endurance Formula** ($T_2 = T_1 \times (D_2 / D_1)^{1.06}$) to benchmark against your best historical efforts.
  - **Trail Race Support:** Adjusts the fatigue exponent ($1.12$) and incorporates **Naismith's running rule** for elevation gain.
- **Zero External Dependencies:** Built entirely with Go's standard library (`net/http`, `math`, `sync`, `time`, etc.).
- **Graceful Shutdown:** Handles OS signals (`SIGINT`, `SIGTERM`) for safe server termination.

---

## 📁 Project Structure

```
RunTracker-Pace-Calculator-API/
├── cmd/
│   └── api/
│       └── main.go               # Server setup, middleware, and graceful shutdown
├── internal/
│   ├── handlers/
│   │   └── run_handler.go        # HTTP route handlers and request/response serialization
│   ├── models/
│   │   └── run.go                # Data schemas, pace & duration formatters
│   ├── predictor/
│   │   ├── predictor.go          # Race prediction math (Riegel formula + Trail elevation)
│   │   └── predictor_test.go     # Unit tests for predictor
│   └── storage/
│       └── memory.go             # Thread-safe in-memory repository
├── .gitignore
├── go.mod
└── README.md
```

---

## 🚀 Getting Started

### Prerequisites
- [Go 1.22+](https://go.dev/dl/) installed.

### Run the Server

```bash
# Clone the repository
git clone https://github.com/qprivh/RunTracker-Pace-Calculator-API.git
cd RunTracker-Pace-Calculator-API

# Run the API server (default port: 8080)
go run ./cmd/api

# Or specify a custom port
PORT=9000 go run ./cmd/api
```

---

## 📡 API Reference & Testing with `curl`

### 1. Health Check
```bash
curl -X GET http://localhost:8080/health
```
**Response:**
```json
{
  "status": "ok",
  "service": "RunTracker-API"
}
```

---

### 2. Log a Run (`POST /api/v1/runs`)
Logs a new running session and automatically calculates pace.

```bash
curl -X POST http://localhost:8080/api/v1/runs \
  -H "Content-Type: application/json" \
  -d '{
    "distance_km": 10.0,
    "duration_minutes": 48.5,
    "notes": "Morning tempo run"
  }'
```

**Response (`201 Created`):**
```json
{
  "id": "run-1",
  "distance_km": 10,
  "duration_minutes": 48.5,
  "pace_min_per_km": 4.85,
  "pace_formatted": "4:51 min/km",
  "date": "2026-08-15T07:30:00Z",
  "notes": "Morning tempo run"
}
```

---

### 3. List All Logged Runs (`GET /api/v1/runs`)
```bash
curl -X GET http://localhost:8080/api/v1/runs
```

**Response (`200 OK`):**
```json
{
  "total": 1,
  "runs": [
    {
      "id": "run-1",
      "distance_km": 10,
      "duration_minutes": 48.5,
      "pace_min_per_km": 4.85,
      "pace_formatted": "4:51 min/km",
      "date": "2026-08-15T07:30:00Z",
      "notes": "Morning tempo run"
    }
  ]
}
```

---

### 4. Get a Run by ID (`GET /api/v1/runs/{id}`)
```bash
curl -X GET http://localhost:8080/api/v1/runs/run-1
```

---

### 5. Predict Race Finish Times (`POST /api/v1/predict`)

Predicts your finish time based on your historical logged runs.

#### Example A: Half Marathon Prediction
```bash
curl -X POST http://localhost:8080/api/v1/predict \
  -H "Content-Type: application/json" \
  -d '{
    "race_type": "half_marathon"
  }'
```

**Response (`200 OK`):**
```json
{
  "race_type": "half_marathon",
  "target_distance_km": 21.0975,
  "predicted_time_minutes": 107.24,
  "predicted_time_formatted": "01:47:14",
  "predicted_pace_formatted": "5:05 min/km",
  "historical_runs_analyzed": 3,
  "methodology": "Pete Riegel Endurance Model (exponent 1.06) benchmarked on best past effort (10.00 km in 48:30)"
}
```

#### Example B: Trail Race with Elevation Gain
```bash
curl -X POST http://localhost:8080/api/v1/predict \
  -H "Content-Type: application/json" \
  -d '{
    "race_type": "trail_25k",
    "elevation_gain_meters": 750
  }'
```

**Response (`200 OK`):**
```json
{
  "race_type": "trail_25k",
  "target_distance_km": 25,
  "elevation_gain_meters": 750,
  "predicted_time_minutes": 142.15,
  "predicted_time_formatted": "02:22:09",
  "predicted_pace_formatted": "5:41 min/km",
  "historical_runs_analyzed": 3,
  "methodology": "Pete Riegel Endurance Model (exponent 1.12) benchmarked on best past effort (10.00 km in 48:30) with +750m elevation penalty adjustment (+6.0 min)"
}
```

Supported `race_type` presets:
- `5k` (5 km)
- `10k` (10 km)
- `half_marathon` (21.0975 km)
- `marathon` (42.195 km)
- `trail_15k` (15 km)
- `trail_25k` (25 km)
- `trail_50k` (50 km)
- Or pass `target_distance_km` with any custom distance.

---

### 6. Delete a Run (`DELETE /api/v1/runs/{id}`)
```bash
curl -X DELETE http://localhost:8080/api/v1/runs/run-1
```

---

## 🧪 Running Unit Tests

```bash
go test -v ./...
```

---

## 📄 License
MIT License.
