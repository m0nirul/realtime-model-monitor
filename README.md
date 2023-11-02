# realtime-model-monitor

A Go-based framework for real-time monitoring, explanation, and drift detection of deployed machine learning models. It provides transparency and reliability for production ML systems by continuously monitoring model predictions, offering insights into their decisions, and alerting on performance degradation.

## Features

*   **Framework-agnostic integration**: Via gRPC API for inference logging.
*   **Real-time Drift Detection**: Algorithms for inputs and outputs.
*   **Explainable AI (XAI)**: On-demand and continuous analysis using methods like LIME/SHAP.
*   **Configurable Alerting**: For performance anomalies and detected drift events.
*   **Pluggable Data Store**: Persist historical inference data, explanations, and drift metrics.

## Installation

This project requires Go 1.22 or newer.

1.  **Clone the repository**:
    ```bash
    git clone https://github.com/your-username/realtime-model-monitor.git
    cd realtime-model-monitor
    ```

2.  **Initialize Go module and download dependencies**:
    ```bash
    go mod tidy
    ```

3.  **Generate Protobuf Go code**:
    ```bash
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
    protoc --go_out=. --go_opt=paths=source_relative \
           --go-grpc_out=. --go-grpc_opt=paths=source_relative \
           api/proto/monitor.proto
    ```
    *Note: `protoc` must be installed on your system. Refer to [protobuf documentation](https://grpc.io/docs/protoc-installation/) for installation instructions.*

## Usage

To start the monitoring service:

```bash
go run main.go
```

The service will start a gRPC server, listening for inference logging requests and providing monitoring capabilities. Configuration can be adjusted via environment variables (e.g., `MONITOR_PORT`, `DATASTORE_TYPE`, `DATASTORE_CONN_STRING`).

### Example (Conceptual gRPC call)

```go
// client-side pseudo-code
conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
defer conn.Close()
client := monitor.NewModelMonitorServiceClient(conn)

_, err = client.LogInference(context.Background(), &monitor.InferenceLogRequest{
    ModelId: "fraud-detector-v1",
    Timestamp: timestamppb.Now(),
    // For real usage, convert Go map to *structpb.Struct using structpb.NewStruct
    // For simplicity, showing conceptual data here.
    // InputFeatures: structpb.NewStruct(map[string]interface{}{"age": 30, "amount": 100.50})
})
// Handle response
```
