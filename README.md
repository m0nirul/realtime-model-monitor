# Realtime Model Monitor

A Go-based framework for real-time monitoring, explanation, and drift detection of deployed machine learning models.

## Features

-   **Framework-agnostic Model Integration**: Seamlessly log inference data via gRPC/HTTP API, integrating with any ML framework.
-   **Real-time Drift Detection**: Incorporates data and concept drift detection algorithms for inputs and outputs.
-   **Explainable AI (XAI)**: On-demand and continuous XAI analysis using methods like LIME or SHAP (implementations/wrappers).
-   **Configurable Alerting**: System for performance anomalies and detected drift events.
-   **Pluggable Data Storage**: Persist historical inference data, explanations, and drift metrics to various data stores.

## Getting Started

### Prerequisites

-   Go 1.18+
-   Protocol Buffers compiler (`protoc`) if you intend to generate client code from the `.proto` definitions.

### Running the Server

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/your-org/realtime-model-monitor.git
    cd realtime-model-monitor
    ```
2.  **Run the server:**
    ```bash
    go run main.go
    ```
    By default, the server will listen on `localhost:8080` for gRPC requests.

## Configuration

The Realtime Model Monitor can be configured through environment variables. The `internal/config/config.go` module defines the available options and their default values.

Key configuration options include:
-   `SERVER_GRPC_PORT`: Port for the gRPC server (default: `8080`)
-   `STORAGE_TYPE`: Type of data storage to use (e.g., `inmemory`, `postgres`, `s3`) (default: `inmemory`)
-   `STORAGE_INMEMORY_MAX_ENTRIES`: Maximum entries for the in-memory storage (default: `1000`)

**Example:** To run the server on port 9090 with a different storage limit:
```bash
SERVER_GRPC_PORT=9090 STORAGE_INMEMORY_MAX_ENTRIES=5000 go run main.go
```

## API

The core monitoring API is defined using Protocol Buffers in `api/proto/monitor.proto`. Clients can interact with the server primarily using gRPC.

### Example: Logging an Inference

```go
package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"

	monitorpb "realtime-model-monitor/api/proto"
)

func main() {
	conn, err := grpc.Dial("localhost:8080", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	client := monitorpb.NewMonitorServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// Log a sample inference
	logRequest := &monitorpb.LogInferenceRequest{
		ModelId: "fraud-detection-v1",
		InputFeatures: map[string]string{
			"transaction_amount": "150.75",
			"account_age_days":   "365",
			"device_type":        "mobile",
		},
		Predictions: map[string]string{
			"is_fraud": "false",
			"score":    "0.123",
		},
		Timestamp: time.Now().UnixMilli(),
	}

	_, err = client.LogInference(ctx, logRequest)
	if err != nil {
		log.Fatalf("could not log inference: %v", err)
	}
	log.Printf("Inference logged successfully for model: %s", logRequest.ModelId)
}
```

## Contributing

Details on how to contribute to the project will be added soon.
