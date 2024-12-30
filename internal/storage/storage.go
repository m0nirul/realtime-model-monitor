package storage

import (
	"context"
	"time"
)

// InferenceRecord represents a single inference event to be stored.
type InferenceRecord struct {
	ModelID           string
	InferenceID       string
	InputFeatures     map[string]string
	OutputPredictions map[string]string
	Timestamp         time.Time
}

// InferenceStorage defines the interface for storing and retrieving inference records.
type InferenceStorage interface {
	StoreInference(ctx context.Context, record InferenceRecord) error
	// Other methods for retrieval, querying, etc., can be added later.
}