package storage

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/qprivh/RunTracker-Pace-Calculator-API/internal/models"
)

var (
	ErrRunNotFound = errors.New("run not found")
)

// RunStore defines interface for data persistence.
type RunStore interface {
	Create(req models.CreateRunRequest) (models.Run, error)
	GetAll() []models.Run
	GetByID(id string) (models.Run, error)
	Delete(id string) error
}

// MemoryRunStore is a thread-safe in-memory implementation of RunStore.
type MemoryRunStore struct {
	mu     sync.RWMutex
	runs   map[string]models.Run
	seq    int
}

// NewMemoryRunStore initializes an in-memory run store.
func NewMemoryRunStore() *MemoryRunStore {
	return &MemoryRunStore{
		runs: make(map[string]models.Run),
	}
}

// Create calculates pace and saves the run.
func (s *MemoryRunStore) Create(req models.CreateRunRequest) (models.Run, error) {
	if req.DistanceKM <= 0 {
		return models.Run{}, errors.New("distance must be greater than 0")
	}
	if req.DurationMinutes <= 0 {
		return models.Run{}, errors.New("duration must be greater than 0")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.seq++
	id := fmt.Sprintf("run-%d", s.seq)

	pace := req.DurationMinutes / req.DistanceKM
	runDate := time.Now()
	if req.Date != nil && !req.Date.IsZero() {
		runDate = *req.Date
	}

	run := models.Run{
		ID:              id,
		DistanceKM:      req.DistanceKM,
		DurationMinutes: req.DurationMinutes,
		PaceMinPerKM:    pace,
		PaceFormatted:   models.FormatPace(pace),
		Date:            runDate,
		Notes:           req.Notes,
	}

	s.runs[id] = run
	return run, nil
}

// GetAll returns all logged runs sorted by date descending.
func (s *MemoryRunStore) GetAll() []models.Run {
	s.mu.RLock()
	defer s.mu.RUnlock()

	res := make([]models.Run, 0, len(s.runs))
	for _, r := range s.runs {
		res = append(res, r)
	}
	return res
}

// GetByID fetches a specific run by ID.
func (s *MemoryRunStore) GetByID(id string) (models.Run, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	run, ok := s.runs[id]
	if !ok {
		return models.Run{}, ErrRunNotFound
	}
	return run, nil
}

// Delete removes a run by ID.
func (s *MemoryRunStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.runs[id]; !ok {
		return ErrRunNotFound
	}
	delete(s.runs, id)
	return nil
}
