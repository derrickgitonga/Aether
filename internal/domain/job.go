package domain

import "context"

type JobStatus string

const (
	StatusPending   JobStatus = "PENDING"
	StatusRunning   JobStatus = "RUNNING"
	StatusCompleted JobStatus = "COMPLETED"
	StatusFailed    JobStatus = "FAILED"
)

type InfrastructureJob struct {
	ID           string    `json:"id"`
	ProjectName  string    `json:"project_name"`
	Region       string    `json:"region"`
	InstanceSize string    `json:"instance_size"`
	Status       JobStatus `json:"status"`
	Logs         string    `json:"logs"`
	CreatedAt    int64     `json:"created_at"`
}

type Provisioner interface {
	Provision(ctx context.Context, job *InfrastructureJob, logFunc func(string)) error
}

type JobRepository interface {
	Save(ctx context.Context, job *InfrastructureJob) error
	GetByID(ctx context.Context, id string) (*InfrastructureJob, error)
	UpdateStatus(ctx context.Context, id string, status JobStatus, logs string) error
	List(ctx context.Context) ([]*InfrastructureJob, error)
}
