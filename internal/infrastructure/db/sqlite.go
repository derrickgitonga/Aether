package db

import (
	"aether/internal/domain"
	"context"
	"database/sql"
	"sync"

	_ "modernc.org/sqlite"
)

type SQLiteJobRepository struct {
	db *sql.DB
	mu sync.Mutex
}

func NewSQLiteJobRepository(dbPath string) (*SQLiteJobRepository, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// Set connection limits to prevent "database is locked" errors in SQLite
	db.SetMaxOpenConns(1)

	query := `
	CREATE TABLE IF NOT EXISTS jobs (
		id TEXT PRIMARY KEY,
		project_name TEXT,
		region TEXT,
		instance_size TEXT,
		status TEXT,
		logs TEXT,
		created_at INTEGER
	);`

	_, err = db.Exec(query)
	if err != nil {
		return nil, err
	}

	return &SQLiteJobRepository{db: db}, nil
}

func (r *SQLiteJobRepository) Save(ctx context.Context, job *domain.InfrastructureJob) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	query := `INSERT INTO jobs (id, project_name, region, instance_size, status, logs, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query, job.ID, job.ProjectName, job.Region, job.InstanceSize, job.Status, job.Logs, job.CreatedAt)
	return err
}

func (r *SQLiteJobRepository) GetByID(ctx context.Context, id string) (*domain.InfrastructureJob, error) {
	query := `SELECT id, project_name, region, instance_size, status, logs, created_at FROM jobs WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var job domain.InfrastructureJob
	err := row.Scan(&job.ID, &job.ProjectName, &job.Region, &job.InstanceSize, &job.Status, &job.Logs, &job.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *SQLiteJobRepository) UpdateStatus(ctx context.Context, id string, status domain.JobStatus, logs string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	query := `UPDATE jobs SET status = ?, logs = COALESCE(logs, '') || '\n' || ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, status, logs, id)
	return err
}

func (r *SQLiteJobRepository) List(ctx context.Context) ([]*domain.InfrastructureJob, error) {
	query := `SELECT id, project_name, region, instance_size, status, logs, created_at FROM jobs ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*domain.InfrastructureJob
	for rows.Next() {
		var job domain.InfrastructureJob
		err := rows.Scan(&job.ID, &job.ProjectName, &job.Region, &job.InstanceSize, &job.Status, &job.Logs, &job.CreatedAt)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, &job)
	}
	return jobs, nil
}
