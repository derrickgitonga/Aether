package worker

import (
	"aether/internal/domain"
	"context"
	"log"
	"sync"
)

type WorkerPool struct {
	provisioner domain.Provisioner
	repository  domain.JobRepository
	jobQueue    chan *domain.InfrastructureJob
	numWorkers  int
	wg          sync.WaitGroup
}

func NewWorkerPool(provisioner domain.Provisioner, repository domain.JobRepository, numWorkers int) *WorkerPool {
	return &WorkerPool{
		provisioner: provisioner,
		repository:  repository,
		jobQueue:    make(chan *domain.InfrastructureJob, 100),
		numWorkers:  numWorkers,
	}
}

func (wp *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < wp.numWorkers; i++ {
		wp.wg.Add(1)
		go wp.worker(ctx)
	}
}

func (wp *WorkerPool) Enqueue(job *domain.InfrastructureJob) {
	wp.jobQueue <- job
}

func (wp *WorkerPool) worker(ctx context.Context) {
	defer wp.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-wp.jobQueue:
			if !ok {
				return
			}
			wp.processJob(ctx, job)
		}
	}
}

func (wp *WorkerPool) processJob(ctx context.Context, job *domain.InfrastructureJob) {
	log.Printf("Starting job %s for project %s", job.ID, job.ProjectName)

	err := wp.repository.UpdateStatus(ctx, job.ID, domain.StatusRunning, "")
	if err != nil {
		log.Printf("Failed to update status for job %s: %v", job.ID, err)
		return
	}

	err = wp.provisioner.Provision(ctx, job, func(logStr string) {
		_ = wp.repository.UpdateStatus(ctx, job.ID, domain.StatusRunning, logStr)
	})
	if err != nil {
		log.Printf("Job %s failed: %v", job.ID, err)
		_ = wp.repository.UpdateStatus(ctx, job.ID, domain.StatusFailed, err.Error())
		return
	}

	err = wp.repository.UpdateStatus(ctx, job.ID, domain.StatusCompleted, "Success")
	if err != nil {
		log.Printf("Failed to mark job %s as completed: %v", job.ID, err)
	}
}

func (wp *WorkerPool) Stop() {
	close(wp.jobQueue)
	wp.wg.Wait()
}
