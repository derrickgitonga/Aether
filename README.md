# Aether: Self-Service Infrastructure Portal

Aether is a high-performance, self-service infrastructure portal designed for developers to provision cloud resources via a centralized web interface.

## System Design

Aether follows a **Hexagonal (Ports and Adapters) Architecture** to ensure loose coupling between core business logic and external infrastructure (API, Database, Terraform).

### Folder Hierarchy
- `cmd/aether/`: Entry point for the Go application.
- `internal/domain/`: Core entities and interfaces (Jobs, Provisioner).
- `internal/usecase/`: Application-specific business rules (Infrastructure orchestration, Cost validation).
- `internal/api/`: REST API handlers using Gin.
- `internal/infrastructure/`: Implementation details (SQLite for state, Terraform for provisioning).
- `internal/worker/`: Concurrency management.
- `web/`: Next.js frontend components.
- `terraform/modules/`: Base Terraform templates.

## Concurrency Model: Worker Pool

Provisioning infrastructure is a long-running task that cannot block the main API request/response cycle. Aether implements a **Worker Pool pattern** to handle this:

1. **Job Enqueueing**: When a user submits a provisioning request, the API validates the request (e.g., Cost Policy) and creates a "Job" in the SQLite database with a `PENDING` status.
2. **Worker Pool**: A fixed number of background goroutines (Workers) are initialized at startup. They listen on a buffered Go channel.
3. **Task Execution**: The job is pushed onto the channel. An idle worker picks up the job, updates its status to `RUNNING`, and executes the Terraform plan/apply process programmatically using `terraform-exec`.
4. **State Management**: As the Terraform process runs, logs are captured and stored in the database. Upon completion (success or failure), the worker updates the job's final status.
5. **Real-time Monitoring**: The frontend polls the backend to display the real-time status and logs of each deployment.

## Automation & Safety

- **Validation Layer**: Every request is checked against a cost policy. For example, requests for instances larger than `t3.medium` are rejected before they reach the worker pool.
- **Graceful Shutdown**: The backend captures termination signals to allow workers to finish their current tasks (or reach a safe checkpoint) before exiting.
- **Modular Infrastructure**: Terraform templates are kept separate from the backend logic, allowing for easy updates to the underlying infrastructure modules.

## Getting Started

1. Ensure Go 1.21+ is installed.
2. Ensure Terraform is installed and in your PATH.
3. Run the backend: `go run cmd/aether/main.go`.
4. The server will start on `:8080`.
5. Frontend components are located in `web/` and can be integrated into a Next.js project.
