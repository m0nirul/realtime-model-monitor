package server

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "realtime-model-monitor/api/proto"
	"realtime-model-monitor/internal/storage" // Import the new storage package
)

// MonitorService implements the gRPC server for model monitoring.
type MonitorService struct {
	pb.UnimplementedMonitorServiceServer
	Storage storage.InferenceStorage // Add storage dependency
}

// NewMonitorService creates a new instance of MonitorService.
// It now accepts an InferenceStorage implementation for dependency injection.
func NewMonitorService(storage storage.InferenceStorage) *MonitorService {
	return &MonitorService{
		Storage: storage,
	}
}

// LogInference handles incoming inference requests and stores them using the configured storage.
func (s *MonitorService) LogInference(ctx context.Context, req *pb.InferenceRequest) (*pb.InferenceResponse, error) {
	log.Printf("Received inference for model: %s, ID: %s", req.ModelId, req.InferenceId)

	// Convert gRPC request to internal storage record
	record := storage.InferenceRecord{
		ModelID:           req.ModelId,
		InferenceID:       req.InferenceId,
		InputFeatures:     req.InputFeatures,
		OutputPredictions: req.OutputPredictions,
		Timestamp:         time.Unix(0, req.Timestamp), // Convert nanoseconds timestamp to time.Time
	}

	if err := s.Storage.StoreInference(ctx, record); err != nil {
		log.Printf("Error storing inference: %v", err)
		return &pb.InferenceResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to store inference: %v", err),
		}, nil
	}

	return &pb.InferenceResponse{
		Success: true,
		Message: "Inference logged and stored successfully",
	}, nil
}