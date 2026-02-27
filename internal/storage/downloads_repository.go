package storage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DownloadsRepository struct {
	db *pgxpool.Pool
}

func NewDownloadsrepository(db *pgxpool.Pool) *DownloadsRepository {
	return &DownloadsRepository{db: db}
}

func (r *DownloadsRepository) Create(ctx context.Context, download *Download) error {
	query := `
	INSERT INTO downloads (
	id, url, filename, total_size, download_size, status, num_chunks, priority, metadata
	) VALUES (
	 $1, $2, $3, $4, $5, $6, $7, $8, $9
	)
	  RETURNING id, created_at, updated_at
	`

	if download.ID == uuid.Nil {
		download.ID = uuid.New()
	}

	metadataJSON, err := json.Marshal(download.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	err = r.db.QueryRow(ctx, query,
		download.ID,
		download.URL,
		download.FileName,
		download.TotalSize,
		download.DownloadedSize,
		download.Status,
		download.NumChunks,
		download.Priority,
		metadataJSON,
	).Scan(&download.ID, &download.CreatedAt, &download.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert download: %w", err)
	}

	return nil
}

func (r *DownloadsRepository) GetByID(ctx context.Context, id uuid.UUID) (*Download, error) {
	query := `
	SELECT id, url, filename, total_size, downloaded_size,
		status, error_message, retry_count, num_chunks, priority,
		created_at, updated_at, started_at, completed_at, metadata
	FROM downloads
	WHERE id = $1
	`

	var download Download
	var metadataJSON []byte

	err := r.db.QueryRow(ctx, query, id).Scan(
		&download.ID,
		&download.URL,
		&download.FileName,
		&download.TotalSize,
		&download.DownloadedSize,
		&download.Status,
		&download.ErrorMessage,
		&download.RetryCount,
		&download.NumChunks,
		&download.Priority,
		&download.CreatedAt,
		&download.UpdatedAt,
		&download.StartedAt,
		&download.CompletedAt,
		&metadataJSON,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("download not found: %s", id)
		}
		return nil, fmt.Errorf("query download: %w", err)
	}

	if err := json.Unmarshal(metadataJSON, &download.Metadata); err != nil {
		return nil, fmt.Errorf("unmarshal metadata: %w", err)
	}

	return &download, nil
}

func (r *DownloadsRepository) List(ctx context.Context, status string, limit, offset int) ([]*Download, error) {
	query := `
	SELECT id, url, filename, total_size, downloaded_size,
	status, error_message, retry_count, num_chunks, priority,
	created_at, updated_at, started_at, completed_at, metadata
	FROM downloads
	`

	args := []interface{}{}
	argPosition := 1

	if status != "" {
		query += fmt.Sprintf(" WHERE status = $%d", argPosition)
		args = append(args, status)
		argPosition++
	}

	query += "ORDER BY created_at DESC"

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argPosition)
		args = append(args, limit)
		argPosition++
	}

	if offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argPosition)
		args = append(args, offset)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query downloads: %w", err)
	}
	defer rows.Close()

	var downloads []*Download

	for rows.Next() {
		var download Download
		var metadataJSON []byte

		err := rows.Scan(
			&download.ID,
			&download.URL,
			&download.FileName,
			&download.TotalSize,
			&download.DownloadedSize,
			&download.Status,
			&download.ErrorMessage,
			&download.RetryCount,
			&download.NumChunks,
			&download.Priority,
			&download.CreatedAt,
			&download.UpdatedAt,
			&download.StartedAt,
			&download.CompletedAt,
			&metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("scan download: %w", err)
		}

		if err := json.Unmarshal(metadataJSON, &download.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal metadata: %w", err)
		}

		downloads = append(downloads, &download)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return downloads, nil
}

func (r *DownloadsRepository) GetActive(ctx context.Context) ([]*Download, error) {
	query := `
	SELECT id, url, filename, total_size, downloaded_size,
	status, error_message, retry_count, num_chunks, priority,
	created_at, updated_at, started_at, completed_at, metadata
	FROM downloads
	WHERE status IN ($1, $2)
	ORDER BY priority ASC, created_at ASC
	`

	rows, err := r.db.Query(ctx, query, StatusDownloading, StatusPaused)
	if err != nil {
		return nil, fmt.Errorf("query active downloads: %w", err)
	}
	defer rows.Close()

	var downloads []*Download

	for rows.Next() {
		var download Download
		var metadataJSON []byte

		err := rows.Scan(
			&download.ID,
			&download.URL,
			&download.FileName,
			&download.TotalSize,
			&download.DownloadedSize,
			&download.Status,
			&download.ErrorMessage,
			&download.RetryCount,
			&download.NumChunks,
			&download.Priority,
			&download.CreatedAt,
			&download.UpdatedAt,
			&download.StartedAt,
			&download.CompletedAt,
			&metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("scan download: %w", err)
		}
		if err := json.Unmarshal(metadataJSON, &download.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal metadata: %w", err)
		}
		downloads = append(downloads, &download)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return downloads, nil
}

func (r *DownloadsRepository) Count(ctx context.Context, status string) (int, error) {
	query := "SELECT COUNT(*) FROM downloads"
	args := []interface{}{}

	if status != "" {
		query += " WHERE status = $1"
		args = append(args, status)
	}

	var count int
	err := r.db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count downloads: %w", err)
	}

	return count, nil
}

func (r *DownloadsRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `
	UPDATE downloads
	SET status = $1
	WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("download not found: %s", id)
	}

	return nil
}

func (r *DownloadsRepository) UpdateProgress(ctx context.Context, id uuid.UUID, downloadedSize int64) error {
	query := `
	UPDATE downloads
	SET downloaded_size = $1
	WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, downloadedSize, id)
	if err != nil {
		return fmt.Errorf("update progress: %w", err)
	}

	if result.RowsAffected() == 0 {
	return fmt.Errorf("download not found: %s", id)
	}
	
	return nil
}
