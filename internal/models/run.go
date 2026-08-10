package models

import (
	"fmt"
	"math"
	"time"
)

// Run represents a single running session.
type Run struct {
	ID              string    `json:"id"`
	DistanceKM      float64   `json:"distance_km"`
	DurationMinutes float64   `json:"duration_minutes"`
	PaceMinPerKM    float64   `json:"pace_min_per_km"`
	PaceFormatted   string    `json:"pace_formatted"`
	Date            time.Time `json:"date"`
	Notes           string    `json:"notes,omitempty"`
}

// CreateRunRequest represents the incoming payload to log a run.
type CreateRunRequest struct {
	DistanceKM      float64   `json:"distance_km"`
	DurationMinutes float64   `json:"duration_minutes"`
	Date            *time.Time `json:"date,omitempty"`
	Notes           string    `json:"notes,omitempty"`
}

// PredictionRequest represents parameters for race time estimation.
type PredictionRequest struct {
	RaceType            string  `json:"race_type"`             // e.g. "half_marathon", "marathon", "10k", "trail_25k", "custom"
	TargetDistanceKM    float64 `json:"target_distance_km"`    // required if RaceType == "custom"
	ElevationGainMeters float64 `json:"elevation_gain_meters"` // optional, for trail races
}

// PredictionResponse represents the estimated race completion metrics.
type PredictionResponse struct {
	RaceType               string  `json:"race_type"`
	TargetDistanceKM       float64 `json:"target_distance_km"`
	ElevationGainMeters    float64 `json:"elevation_gain_meters,omitempty"`
	PredictedTimeMinutes   float64 `json:"predicted_time_minutes"`
	PredictedTimeFormatted string  `json:"predicted_time_formatted"`
	PredictedPaceFormatted string  `json:"predicted_pace_formatted"`
	HistoricalRunsAnalyzed int     `json:"historical_runs_analyzed"`
	Methodology            string  `json:"methodology"`
}

// FormatPace converts decimal minutes per km into mm:ss min/km format.
func FormatPace(paceDecimal float64) string {
	if paceDecimal <= 0 || math.IsNaN(paceDecimal) || math.IsInf(paceDecimal, 0) {
		return "0:00 min/km"
	}
	minutes := int(paceDecimal)
	seconds := int(math.Round((paceDecimal - float64(minutes)) * 60))
	if seconds == 60 {
		minutes++
		seconds = 0
	}
	return fmt.Sprintf("%d:%02d min/km", minutes, seconds)
}

// FormatDuration converts total minutes to HH:MM:SS or MM:SS format.
func FormatDuration(totalMinutes float64) string {
	if totalMinutes <= 0 || math.IsNaN(totalMinutes) || math.IsInf(totalMinutes, 0) {
		return "00:00:00"
	}
	totalSeconds := int(math.Round(totalMinutes * 60))
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	seconds := totalSeconds % 60

	if hours > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
