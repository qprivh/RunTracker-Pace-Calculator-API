package predictor

import (
	"testing"
	"time"

	"github.com/qprivh/RunTracker-Pace-Calculator-API/internal/models"
)

func TestPredictFinishTime(t *testing.T) {
	history := []models.Run{
		{
			ID:              "run-1",
			DistanceKM:      10.0,
			DurationMinutes: 50.0, // 5:00 min/km
			Date:            time.Now().Add(-24 * time.Hour),
		},
		{
			ID:              "run-2",
			DistanceKM:      5.0,
			DurationMinutes: 23.5, // 4:42 min/km
			Date:            time.Now(),
		},
	}

	t.Run("Predict Half Marathon", func(t *testing.T) {
		req := models.PredictionRequest{
			RaceType: "half_marathon",
		}
		res, err := PredictFinishTime(history, req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if res.TargetDistanceKM != 21.0975 {
			t.Errorf("expected distance 21.0975, got %f", res.TargetDistanceKM)
		}

		if res.PredictedTimeMinutes <= 0 {
			t.Errorf("expected positive predicted time, got %f", res.PredictedTimeMinutes)
		}
	})

	t.Run("Predict Trail Race with Elevation", func(t *testing.T) {
		req := models.PredictionRequest{
			RaceType:            "trail_25k",
			ElevationGainMeters: 800,
		}
		res, err := PredictFinishTime(history, req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if res.ElevationGainMeters != 800 {
			t.Errorf("expected elevation 800, got %f", res.ElevationGainMeters)
		}
	})
}
