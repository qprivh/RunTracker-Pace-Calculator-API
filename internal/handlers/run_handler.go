package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/qprivh/RunTracker-Pace-Calculator-API/internal/models"
	"github.com/qprivh/RunTracker-Pace-Calculator-API/internal/predictor"
	"github.com/qprivh/RunTracker-Pace-Calculator-API/internal/storage"
)

// RunHandler encapsulates HTTP operations for running sessions.
type RunHandler struct {
	store storage.RunStore
}

// NewRunHandler creates a new RunHandler instance.
func NewRunHandler(store storage.RunStore) *RunHandler {
	return &RunHandler{store: store}
}

// RegisterRoutes sets up routes using Go 1.22+ http.ServeMux patterns.
func (h *RunHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/runs", h.handleCreateRun)
	mux.HandleFunc("GET /api/v1/runs", h.handleGetAllRuns)
	mux.HandleFunc("GET /api/v1/runs/{id}", h.handleGetRunByID)
	mux.HandleFunc("DELETE /api/v1/runs/{id}", h.handleDeleteRun)
	mux.HandleFunc("POST /api/v1/predict", h.handlePredictPost)
	mux.HandleFunc("GET /api/v1/predict", h.handlePredictGet)
}

func (h *RunHandler) handleCreateRun(w http.ResponseWriter, r *http.Request) {
	var req models.CreateRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body: " + err.Error()})
		return
	}

	run, err := h.store.Create(req)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusCreated, run)
}

func (h *RunHandler) handleGetAllRuns(w http.ResponseWriter, r *http.Request) {
	runs := h.store.GetAll()
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(runs),
		"runs":  runs,
	})
}

func (h *RunHandler) handleGetRunByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	run, err := h.store.GetByID(id)
	if err != nil {
		if errors.Is(err, storage.ErrRunNotFound) {
			respondJSON(w, http.StatusNotFound, map[string]string{"error": "run not found"})
			return
		}
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, run)
}

func (h *RunHandler) handleDeleteRun(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := h.store.Delete(id)
	if err != nil {
		if errors.Is(err, storage.ErrRunNotFound) {
			respondJSON(w, http.StatusNotFound, map[string]string{"error": "run not found"})
			return
		}
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "run deleted successfully"})
}

func (h *RunHandler) handlePredictPost(w http.ResponseWriter, r *http.Request) {
	var req models.PredictionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload: " + err.Error()})
		return
	}

	h.executePrediction(w, req)
}

func (h *RunHandler) handlePredictGet(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	raceType := q.Get("race_type")
	distStr := q.Get("target_distance_km")
	elevStr := q.Get("elevation_gain_meters")

	var targetDist, elevation float64
	if distStr != "" {
		targetDist, _ = strconv.ParseFloat(distStr, 64)
	}
	if elevStr != "" {
		elevation, _ = strconv.ParseFloat(elevStr, 64)
	}

	req := models.PredictionRequest{
		RaceType:            raceType,
		TargetDistanceKM:    targetDist,
		ElevationGainMeters: elevation,
	}

	h.executePrediction(w, req)
}

func (h *RunHandler) executePrediction(w http.ResponseWriter, req models.PredictionRequest) {
	history := h.store.GetAll()
	if len(history) == 0 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "no runs recorded yet. Please log some runs before requesting predictions."})
		return
	}

	res, err := predictor.PredictFinishTime(history, req)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, res)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
