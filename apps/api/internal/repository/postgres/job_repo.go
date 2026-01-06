package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pdfbrasil/api/internal/model"
)

// JobRepository handles job database operations
type JobRepository struct {
	db *pgxpool.Pool
}

// NewJobRepository creates a new job repository
func NewJobRepository(db *pgxpool.Pool) *JobRepository {
	return &JobRepository{db: db}
}

// Create creates a new job
func (r *JobRepository) Create(ctx context.Context, job *model.JobCreate) (*model.Job, error) {
	inputFilesJSON, err := json.Marshal(job.InputFiles)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal input files: %w", err)
	}

	query := `
		INSERT INTO jobs (user_id, type, status, input_files, options)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, type, status, progress, input_files, output_file_id,
		          options, error_message, started_at, completed_at, created_at, updated_at
	`

	var j model.Job
	err = r.db.QueryRow(ctx, query,
		job.UserID,
		job.Type,
		model.JobStatusQueued,
		inputFilesJSON,
		job.Options,
	).Scan(
		&j.ID, &j.UserID, &j.Type, &j.Status, &j.Progress,
		&j.InputFiles, &j.OutputFileID, &j.Options, &j.ErrorMessage,
		&j.StartedAt, &j.CompletedAt, &j.CreatedAt, &j.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	return &j, nil
}

// GetByID retrieves a job by ID
func (r *JobRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Job, error) {
	query := `
		SELECT id, user_id, type, status, progress, input_files, output_file_id,
		       options, error_message, started_at, completed_at, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`

	var j model.Job
	err := r.db.QueryRow(ctx, query, id).Scan(
		&j.ID, &j.UserID, &j.Type, &j.Status, &j.Progress,
		&j.InputFiles, &j.OutputFileID, &j.Options, &j.ErrorMessage,
		&j.StartedAt, &j.CompletedAt, &j.CreatedAt, &j.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	return &j, nil
}

// UpdateStatus updates the job status
func (r *JobRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status model.JobStatus) error {
	query := `UPDATE jobs SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status)
	if err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}
	return nil
}

// UpdateProgress updates the job progress
func (r *JobRepository) UpdateProgress(ctx context.Context, id uuid.UUID, progress int) error {
	query := `UPDATE jobs SET progress = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, progress)
	if err != nil {
		return fmt.Errorf("failed to update job progress: %w", err)
	}
	return nil
}

// MarkStarted marks a job as started
func (r *JobRepository) MarkStarted(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE jobs
		SET status = $2, started_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id, model.JobStatusProcessing)
	if err != nil {
		return fmt.Errorf("failed to mark job as started: %w", err)
	}
	return nil
}

// MarkCompleted marks a job as completed with output file
func (r *JobRepository) MarkCompleted(ctx context.Context, id uuid.UUID, outputFileID uuid.UUID) error {
	query := `
		UPDATE jobs
		SET status = $2, progress = 100, output_file_id = $3,
		    completed_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id, model.JobStatusCompleted, outputFileID)
	if err != nil {
		return fmt.Errorf("failed to mark job as completed: %w", err)
	}
	return nil
}

// MarkFailed marks a job as failed with error message
func (r *JobRepository) MarkFailed(ctx context.Context, id uuid.UUID, errorMessage string) error {
	query := `
		UPDATE jobs
		SET status = $2, error_message = $3, completed_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id, model.JobStatusFailed, errorMessage)
	if err != nil {
		return fmt.Errorf("failed to mark job as failed: %w", err)
	}
	return nil
}

// GetUserJobsToday returns the count of jobs created by a user today
func (r *JobRepository) GetUserJobsToday(ctx context.Context, userID uuid.UUID) (int, error) {
	query := `
		SELECT COUNT(*) FROM jobs
		WHERE user_id = $1 AND created_at >= CURRENT_DATE
	`
	var count int
	err := r.db.QueryRow(ctx, query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count user jobs: %w", err)
	}
	return count, nil
}

// GetAnonymousJobsToday returns the count of jobs created by an IP today
func (r *JobRepository) GetAnonymousJobsToday(ctx context.Context, ipAddress string) (int, error) {
	query := `
		SELECT COUNT(*) FROM usage_logs
		WHERE ip_address = $1 AND created_at >= CURRENT_DATE
	`
	var count int
	err := r.db.QueryRow(ctx, query, ipAddress).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count anonymous jobs: %w", err)
	}
	return count, nil
}

// ListByUser returns jobs for a specific user
func (r *JobRepository) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*model.Job, error) {
	query := `
		SELECT id, user_id, type, status, progress, input_files, output_file_id,
		       options, error_message, started_at, completed_at, created_at, updated_at
		FROM jobs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*model.Job
	for rows.Next() {
		var j model.Job
		if err := rows.Scan(
			&j.ID, &j.UserID, &j.Type, &j.Status, &j.Progress,
			&j.InputFiles, &j.OutputFileID, &j.Options, &j.ErrorMessage,
			&j.StartedAt, &j.CompletedAt, &j.CreatedAt, &j.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}
		jobs = append(jobs, &j)
	}

	return jobs, nil
}

// DeleteOldJobs deletes jobs older than the specified duration
func (r *JobRepository) DeleteOldJobs(ctx context.Context, olderThan time.Duration) (int64, error) {
	query := `DELETE FROM jobs WHERE created_at < $1`
	result, err := r.db.Exec(ctx, query, time.Now().Add(-olderThan))
	if err != nil {
		return 0, fmt.Errorf("failed to delete old jobs: %w", err)
	}
	return result.RowsAffected(), nil
}
