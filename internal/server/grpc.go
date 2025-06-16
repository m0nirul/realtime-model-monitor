package server

import (
	"context"
	"fmt"
	"log" // Using log for simplicity for now, will replace with proper logger
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "realtime-model-monitor/api/proto"
	"realtime-model-monitor/internal/storage"
)

// MonitorServer implements the gRPC server for model monitoring.
type MonitorServer struct {
	pb.UnimplementedMonitorServiceServer
	store storage.Storage
}

// NewMonitorServer creates a new MonitorServer instance.
func NewMonitorServer(s storage.Storage) *MonitorServer {
	return &MonitorServer{store: s}
}

// LogInference handles logging an inference request.
func (s *MonitorServer) LogInference(ctx context.Context, req *pb.LogInferenceRequest) (*pb.LogInferenceResponse, error) {
	if req == nil {
		return nil, status.Errorf(codes.InvalidArgument, "request cannot be nil")
	}
	// It's good practice to check if the storage is initialized, though main.go should prevent this.
	if s.store == nil {
		log.Printf("ERROR: Storage backend is nil for LogInference request (model_id: %s)", req.GetModelId())
		return nil, status.Errorf(codes.Internal, "storage backend not initialized")
	}

	record := storage.InferenceRecord{
		ID:        req.GetInferenceId(),
		ModelID:   req.GetModelId(),
		InputData: req.GetInputData(),
		OutputData: req.GetOutputData(),
		Timestamp: time.Now(), // Default to server time
		Metadata:  req.GetMetadata(),
	}
	// Override timestamp if provided in the request
	if req.GetTimestampUnixNano() != 0 {
		record.Timestamp = time.Unix(0, req.GetTimestampUnixNano())
	}

	err := s.store.StoreInference(ctx, record)
	if err != nil {
		log.Printf("ERROR: Failed to store inference record for model %s (id: %s): %v", req.GetModelId(), req.GetInferenceId(), err)
		// Return a proper gRPC status error to the client
		return nil, status.Errorf(codes.Internal, "failed to store inference: %v", err)
	}

	log.Printf("INFO: Inference logged: %s for model %s", req.GetInferenceId(), req.GetModelId())
	return &pb.LogInferenceResponse{
		Message: fmt.Sprintf("Inference %s for model %s logged successfully", req.GetInferenceId(), req.GetModelId()),
	}, nil
}
