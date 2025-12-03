package server

import (
	"context"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"realtime-model-monitor/api/proto"
	"realtime-model-monitor/internal/storage"
)

// GRPCServer implements the MonitorServiceServer interface.
type GRPCServer struct {
	proto.UnimplementedMonitorServiceServer
	storage storage.Storage
}

// NewGRPCServer creates a new GRPCServer.
func NewGRPCServer(s storage.Storage) *GRPCServer {
	return &GRPCServer{
		storage: s,
	}
}

// LogInference logs a model inference request and response.
func (s *GRPCServer) LogInference(ctx context.Context, req *proto.InferenceLogRequest) (*proto.InferenceLogResponse, error) {
	if req == nil {
		return nil, status.Errorf(codes.InvalidArgument, "inference log request cannot be nil")
	}

	// In a real scenario, there might be more complex validation or preprocessing here.
	// For this fix, we focus on the storage interaction and error propagation.

	err := s.storage.StoreInference(ctx, req)
	if err != nil {
		// Log the error for server-side debugging
		log.Printf("ERROR: Failed to store inference log for model '%s': %v", req.GetModelId(), err)
		// Propagate a gRPC error to the client
		return nil, status.Errorf(codes.Internal, "failed to store inference data: %v", err)
	}

	return &proto.InferenceLogResponse{Success: true}, nil
}

// DetectDrift implements proto.MonitorServiceServer.
func (s *GRPCServer) DetectDrift(ctx context.Context, req *proto.DriftDetectionRequest) (*proto.DriftDetectionResponse, error) {
	// Placeholder implementation for drift detection.
	// In a real system, this would trigger drift detection algorithms based on historical data.
	log.Printf("Received drift detection request for model '%s' at timestamp %d", req.ModelId, req.Timestamp)

	// For now, return a placeholder response.
	return &proto.DriftDetectionResponse{
		ModelId:       req.ModelId,
		DriftDetected: false,
		DriftScore:    0.0,
		Message:       "Drift detection not fully implemented yet, returning placeholder.",
	},	nil
}

// GetExplanation implements proto.MonitorServiceServer.
func (s *GRPCServer) GetExplanation(ctx context.Context, req *proto.ExplanationRequest) (*proto.ExplanationResponse, error) {
	// Placeholder implementation for XAI explanation.
	// In a real system, this would trigger XAI analysis (e.g., LIME/SHAP) for a specific inference.
	log.Printf("Received explanation request for inference ID '%s' in model '%s'", req.InferenceId, req.ModelId)

	// For now, return an unimplemented status.
	return nil, status.Errorf(codes.Unimplemented, "GetExplanation method not implemented")
}
