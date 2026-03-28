package usecase

import (
	"aether/internal/domain"
	"aether/internal/worker"
	"context"
	"fmt"
	"time"
	"github.com/google/uuid"
)

type InfrastructureUseCase struct {
	repo        domain.JobRepository
	workerPool  *worker.WorkerPool
}

func NewInfrastructureUseCase(repo domain.JobRepository, wp *worker.WorkerPool) *InfrastructureUseCase {
	return &InfrastructureUseCase{
		repo:       repo,
		workerPool: wp,
	}
}

func (uc *InfrastructureUseCase) Provision(ctx context.Context, projectName, region, instanceSize string) (*domain.InfrastructureJob, error) {
	// Cost Policy Validation
	if !uc.validateCostPolicy(instanceSize) {
		return nil, fmt.Errorf("instance size %s exceeds cost policy for this user", instanceSize)
	}

	job := &domain.InfrastructureJob{
		ID:           uuid.New().String(),
		ProjectName:  projectName,
		Region:       region,
		InstanceSize: instanceSize,
		Status:       domain.StatusPending,
		CreatedAt:    time.Now().Unix(),
	}

	if err := uc.repo.Save(ctx, job); err != nil {
		return nil, err
	}

	uc.workerPool.Enqueue(job)

	return job, nil
}

func (uc *InfrastructureUseCase) validateCostPolicy(instanceSize string) bool {
	// Simplified: no instances larger than t3.medium
	allowedSizes := map[string]bool{
		"t3.micro":  true,
		"t3.small":  true,
		"t3.medium": true,
	}
	return allowedSizes[instanceSize]
}

func (uc *InfrastructureUseCase) GetJob(ctx context.Context, id string) (*domain.InfrastructureJob, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *InfrastructureUseCase) ListJobs(ctx context.Context) ([]*domain.InfrastructureJob, error) {
	return uc.repo.List(ctx)
}
