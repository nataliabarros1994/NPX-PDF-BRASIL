package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pdfbrasil/api/internal/model"
)

// FileRepository handles file database operations
type FileRepository struct {
	db *pgxpool.Pool
}

// NewFileRepository creates a new file repository
func NewFileRepository(db *pgxpool.Pool) *FileRepository {
	return &FileRepository{db: db}
}

// Create creates a new file record
func (r *FileRepository) Create(ctx context.Context, file *model.FileCreate) (*model.File, error) {
	query := `
		INSERT INTO files (user_id, original_name, storage_path, mime_type, size_bytes, page_count, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, original_name, storage_path, mime_type, size_bytes, page_count, expires_at, created_at
	`

	var f model.File
	err := r.db.QueryRow(ctx, query,
		file.UserID,
		file.OriginalName,
		file.StoragePath,
		file.MimeType,
		file.SizeBytes,
		file.PageCount,
		file.ExpiresAt,
	).Scan(
		&f.ID, &f.UserID, &f.OriginalName, &f.StoragePath,
		&f.MimeType, &f.SizeBytes, &f.PageCount, &f.ExpiresAt, &f.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}

	return &f, nil
}

// GetByID retrieves a file by ID
func (r *FileRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.File, error) {
	query := `
		SELECT id, user_id, original_name, storage_path, mime_type, size_bytes, page_count, expires_at, created_at
		FROM files
		WHERE id = $1
	`

	var f model.File
	err := r.db.QueryRow(ctx, query, id).Scan(
		&f.ID, &f.UserID, &f.OriginalName, &f.StoragePath,
		&f.MimeType, &f.SizeBytes, &f.PageCount, &f.ExpiresAt, &f.CreatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get file: %w", err)
	}

	return &f, nil
}

// GetByIDs retrieves multiple files by IDs
func (r *FileRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*model.File, error) {
	query := `
		SELECT id, user_id, original_name, storage_path, mime_type, size_bytes, page_count, expires_at, created_at
		FROM files
		WHERE id = ANY($1)
	`

	rows, err := r.db.Query(ctx, query, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to query files: %w", err)
	}
	defer rows.Close()

	var files []*model.File
	for rows.Next() {
		var f model.File
		if err := rows.Scan(
			&f.ID, &f.UserID, &f.OriginalName, &f.StoragePath,
			&f.MimeType, &f.SizeBytes, &f.PageCount, &f.ExpiresAt, &f.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan file: %w", err)
		}
		files = append(files, &f)
	}

	return files, nil
}

// Delete deletes a file record
func (r *FileRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM files WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// GetExpiredFiles returns files that have expired
func (r *FileRepository) GetExpiredFiles(ctx context.Context, limit int) ([]*model.File, error) {
	query := `
		SELECT id, user_id, original_name, storage_path, mime_type, size_bytes, page_count, expires_at, created_at
		FROM files
		WHERE expires_at < NOW()
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query expired files: %w", err)
	}
	defer rows.Close()

	var files []*model.File
	for rows.Next() {
		var f model.File
		if err := rows.Scan(
			&f.ID, &f.UserID, &f.OriginalName, &f.StoragePath,
			&f.MimeType, &f.SizeBytes, &f.PageCount, &f.ExpiresAt, &f.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan file: %w", err)
		}
		files = append(files, &f)
	}

	return files, nil
}

// DeleteExpiredFiles deletes expired file records and returns their storage paths
func (r *FileRepository) DeleteExpiredFiles(ctx context.Context) ([]string, error) {
	// First get the storage paths
	query := `
		DELETE FROM files
		WHERE expires_at < NOW()
		RETURNING storage_path
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to delete expired files: %w", err)
	}
	defer rows.Close()

	var paths []string
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, fmt.Errorf("failed to scan path: %w", err)
		}
		paths = append(paths, path)
	}

	return paths, nil
}

// UpdateExpiration updates a file's expiration time
func (r *FileRepository) UpdateExpiration(ctx context.Context, id uuid.UUID, expiresAt time.Time) error {
	query := `UPDATE files SET expires_at = $2 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to update file expiration: %w", err)
	}
	return nil
}

// GetUserFileCount returns the number of files for a user
func (r *FileRepository) GetUserFileCount(ctx context.Context, userID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM files WHERE user_id = $1 AND expires_at > NOW()`
	var count int
	err := r.db.QueryRow(ctx, query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count user files: %w", err)
	}
	return count, nil
}

// GetTotalSize returns the total size of files for a user
func (r *FileRepository) GetTotalSize(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `SELECT COALESCE(SUM(size_bytes), 0) FROM files WHERE user_id = $1 AND expires_at > NOW()`
	var size int64
	err := r.db.QueryRow(ctx, query, userID).Scan(&size)
	if err != nil {
		return 0, fmt.Errorf("failed to get total file size: %w", err)
	}
	return size, nil
}

// UpdatePageCount updates the page count for a file
func (r *FileRepository) UpdatePageCount(ctx context.Context, id uuid.UUID, pageCount int) error {
	query := `UPDATE files SET page_count = $2 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, pageCount)
	if err != nil {
		return fmt.Errorf("failed to update page count: %w", err)
	}
	return nil
}
