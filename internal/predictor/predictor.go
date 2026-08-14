package predictor

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/qprivh/RunTracker-Pace-Calculator-API/internal/models"
)

var StandardDistances = map[string]float64{
	"5k":            5.0,
	"10k":           10.0,
	"half_marathon": 21.0975,
	"marathon":      42.195,
	"trail_15k":     15.0,
	"trail_25k":     25.0,
	"trail_50k":     50.0,
}

// PredictFinishTime estimates finish time based on historical runs and target distance.
// Uses Pete Riegel's endurance formula: T2 = T1 * (D2 / D1)^1.06
// For trail races, applies an adjusted fatigue exponent and elevation gain factor (Naismith's running rule).
func PredictFinishTime(history []models.Run, req models.PredictionRequest) (models.PredictionResponse, error) {
	if len(history) == 0 {
		return models.PredictionResponse{}, errors.New("no historical runs available for prediction")
	}

	raceType := strings.ToLower(strings.TrimSpace(req.RaceType))
	var targetDistance float64

	if dist, ok := StandardDistances[raceType]; ok {
		targetDistance = dist
	} else if req.TargetDistanceKM > 0 {
		targetDistance = req.TargetDistanceKM
		if raceType == "" {
			raceType = fmt.Sprintf("custom_%.1fkm", targetDistance)
		}
	} else {
		return models.PredictionResponse{}, fmt.Errorf("invalid race type '%s' and no valid target_distance_km provided. Supported: 5k, 10k, half_marathon, marathon, trail_15k, trail_25k, trail_50k, or custom", req.RaceType)
	}

	// Find the most relevant benchmark run from history:
	// Prioritize the longest and best paced runs (highest equivalent velocity)
	var bestEquivalentTime float64 = math.MaxFloat64
	var baseRun models.Run
	isTrail := strings.HasPrefix(raceType, "trail") || req.ElevationGainMeters > 0

	// Exponent for Riegel's formula: standard road is 1.06; technical trail is ~1.12
	fatigueExponent := 1.06
	if isTrail {
		fatigueExponent = 1.12
	}

	for _, r := range history {
		if r.DistanceKM <= 0 || r.DurationMinutes <= 0 {
			continue
		}
		// Calculate predicted time from this individual historical run
		predTime := r.DurationMinutes * math.Pow(targetDistance/r.DistanceKM, fatigueExponent)

		// Select run that yields the best realistic prediction
		if predTime < bestEquivalentTime {
			bestEquivalentTime = predTime
			baseRun = r
		}
	}

	if baseRun.DistanceKM == 0 {
		return models.PredictionResponse{}, errors.New("insufficient valid historical run data")
	}

	// Add elevation penalty for trail runs if specified:
	// Naismith's running rule adds approx 6-10 minutes per 1000m of ascent (0.008 min per meter)
	elevationPenaltyMin := 0.0
	if req.ElevationGainMeters > 0 {
		elevationPenaltyMin = req.ElevationGainMeters * 0.008
		bestEquivalentTime += elevationPenaltyMin
	}

	avgPredictedPace := bestEquivalentTime / targetDistance

	methodology := fmt.Sprintf(
		"Pete Riegel Endurance Model (exponent %.2f) benchmarked on best past effort (%.2f km in %s)",
		fatigueExponent, baseRun.DistanceKM, models.FormatDuration(baseRun.DurationMinutes),
	)
	if req.ElevationGainMeters > 0 {
		methodology += fmt.Sprintf(" with +%.0fm elevation penalty adjustment (+%.1f min)", req.ElevationGainMeters, elevationPenaltyMin)
	}

	return models.PredictionResponse{
		RaceType:               raceType,
		TargetDistanceKM:       targetDistance,
		ElevationGainMeters:    req.ElevationGainMeters,
		PredictedTimeMinutes:   math.Round(bestEquivalentTime*100) / 100,
		PredictedTimeFormatted: models.FormatDuration(bestEquivalentTime),
		PredictedPaceFormatted: models.FormatPace(avgPredictedPace),
		HistoricalRunsAnalyzed: len(history),
		Methodology:            methodology,
	}, nil
}
