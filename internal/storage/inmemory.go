package storage

import (
	"context"
	"fmt"
	"sync"
)

// InMemoryStorage implements InferenceStorage for demonstration purposes, storing data in memory.
type InMemoryStorage struct {
	mu         sync.RWMutex
	inferences []InferenceRecord
	idx        map[string]int // Optional: To quickly check for existing inference_id, if needed
}

// NewInMemoryStorage creates a new instance of InMemoryStorage.
func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		inferences: make([]InferenceRecord, 0),
		idx:        make(map[string]int),
	}
}

// StoreInference adds an inference record to the in-memory store.
func (s *InMemoryStorage) StoreInference(_ context.Context, record InferenceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// For simplicity, we just append. In a real scenario, you might want to prevent duplicates
	// or update existing records based on InferenceID.
	s.inferences = append(s.inferences, record)
	s.idx[record.InferenceID] = len(s.inferences) - 1 // Store index for lookup
	fmt.Printf("Stored inference for model '%s', inference ID '%s'. Total: %d\n", record.ModelID, record.InferenceID, len(s.inferences))
	return nil
}

// GetInferenceByID (example for future use) retrieves an inference record by its ID.
func (s *InMemoryStorage) GetInferenceByID(_ context.Context, inferenceID string) (*InferenceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if idx, ok := s.idx[inferenceID]; ok && idx < len(s.inferences) {
		return &s.inferences[idx], nil
	}
	return nil, fmt.Errorf("inference with ID %s not found", inferenceID)
}

// GetAllInferences (example for future use) retrieves all stored inference records.
func (s *InMemoryStorage) GetAllInferences(_ context.Context) ([]InferenceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// Return a copy to prevent external modification
	records := make([]InferenceRecord, len(s.inferences))
	copy(records, s.inferences)
	return records, nil
}